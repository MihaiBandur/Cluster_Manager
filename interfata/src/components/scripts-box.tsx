import { useEffect, useState } from 'react'
import type { SubmitEvent } from 'react'
import { expand, getAll, getJson, isUnauthorized, messageOf, send } from '../api.ts'
import type { Collection } from '../api.ts'
import type { Session } from '../auth.ts'
import type { Script } from '../types.ts'

interface ScriptsBoxProps {
  title: string // numele calculatorului sau al clusterului
  scriptsHref: string // _links.scripts al calculatorului/clusterului
  session: Session
  onChanged: () => void // dupa instalare/revocare: panoul isi reciteste lista (numarul de scripturi)
  onClose: () => void
  onOpenTask?: (href: string) => void // dupa lansare: urmareste task-ul in tabul Task-uri
  onUnauthenticated: () => void
}

// Task-ul lansat ultima data din caseta: numele scriptului si Location din raspunsul 202.
interface Launched {
  name: string
  href: string | null
}

const SCRIPTS = '/api/manager/scripts?items_per_page=100'

// Scripturile instalate pe un calculator sau pe un cluster (SP 1.3, L6 2.2). Componenta e aceeasi
// pentru amandoua: ce se poate face aflam din link-uri (add, delete, cluster), nu din tipul tintei.
function ScriptsBox({ title, scriptsHref, session, onChanged, onClose, onOpenTask, onUnauthenticated }: ScriptsBoxProps) {
  const [page, setPage] = useState<Collection<Script> | null>(null)
  const [all, setAll] = useState<Script[]>([]) // toate scripturile, pentru lista de instalare
  const [reload, setReload] = useState(0)
  const [scriptId, setScriptId] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [launched, setLaunched] = useState<Launched | null>(null)

  useEffect(() => {
    let ignore = false
    // ?verbose: scripturile complete (nume, cai), nu doar id + _links (L3 2.1).
    getJson<Collection<Script>>(`${scriptsHref}?verbose&items_per_page=100`, session.token)
      .then(async (installed) => {
        // Lista tuturor scripturilor ne trebuie doar daca avem voie sa instalam (link-ul add).
        const scripts = installed._links.add ? await getAll<Script>(SCRIPTS, session.token) : []
        if (ignore) return
        setPage(installed)
        setAll(scripts)
      })
      .catch((e) => {
        if (ignore) return
        if (isUnauthorized(e)) onUnauthenticated()
        else setError(messageOf(e))
      })
    return () => {
      ignore = true
    }
  }, [scriptsHref, session.token, reload, onUnauthenticated])

  const taskHref = launched?.href // null daca Location nu e expus prin CORS
  const add = page?._links.add // sablonul PUT .../scripts/{scriptId}, doar pentru admin
  const cluster = page?._links.cluster // calculatorul e intr-un cluster: scripturile se schimba acolo

  // In lista de instalare apar doar scripturile care nu sunt deja instalate aici.
  const installedIds = new Set(page?.items.map((script) => script.id))
  const candidates = all.filter((script) => !installedIds.has(script.id))

  const showError = (e: unknown) => {
    if (isUnauthorized(e)) onUnauthenticated()
    else setError(messageOf(e))
  }

  const handleInstall = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!add || !scriptId) return
    setError(null)
    setBusy(true)
    try {
      await send(expand(add, { scriptId }), session.token) // PUT -> 201 (nou) sau 204 (era deja)
      setScriptId('')
      setReload((r) => r + 1)
      onChanged()
    } catch (err) {
      showError(err) // ex. 409: clusterul nu are niciun calculator
    } finally {
      setBusy(false)
    }
  }

  const handleRevoke = async (script: Script) => {
    const remove = script._links.delete // DELETE .../scripts/{scriptId}: scriptul ramane in /scripts
    if (!remove || !window.confirm(`Revoci scriptul ${script.name} de pe ${title}?`)) return
    setError(null)
    setBusy(true)
    try {
      await send(remove, session.token)
      setReload((r) => r + 1)
      onChanged()
    } catch (err) {
      showError(err)
    } finally {
      setBusy(false)
    }
  }

  // Maintainerul ruleaza scriptul pe tinta (calculator sau tot clusterul). JMS raspunde 202 Accepted:
  // cererea e primita, rularea abia incepe (RFC 9110, 15.3.3). Location duce la task-ul din
  // Job Status; browserul il poate citi doar pentru ca JMS il expune prin CORS (L6 1.2, pct. 4).
  const handleRun = async (script: Script) => {
    const run = script._links.run // POST .../scripts/{scriptId}/tasks, fara corp
    if (!run) return
    setError(null)
    setLaunched(null)
    setBusy(true)
    try {
      const response = await send(run, session.token)
      setLaunched({ name: script.name, href: response.headers.get('Location') })
    } catch (err) {
      showError(err) // ex. 409: scriptul e inactiv
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="details">
      <h3>Scripturi pe {title}</h3>
      {error && <p className="error">{error}</p>}
      {launched && (
        <p className="notice">
          Task lansat pentru {launched.name} (202 Accepted).{' '}
          {taskHref && onOpenTask && (
            <button onClick={() => onOpenTask(taskHref)}>Urmareste task-ul</button>
          )}
        </p>
      )}
      {cluster && (
        <p className="notice">
          Calculatorul face parte dintr-un cluster: scripturile lui se instaleaza si se revoca din
          tabul Clustere, pentru tot clusterul.
        </p>
      )}
      {page === null ? (
        <p>Se incarca...</p>
      ) : page.items.length === 0 ? (
        <p>Niciun script instalat.</p>
      ) : (
        <ul>
          {page.items.map((script) => (
            <li key={script.id}>
              {script.name} ({script.store_comp}){!script.is_active && ' - inactiv'}{' '}
              {script._links.run && (
                <button disabled={busy} onClick={() => handleRun(script)}>Ruleaza</button>
              )}
              {script._links.delete && (
                <button disabled={busy} onClick={() => handleRevoke(script)}>Revoca</button>
              )}
            </li>
          ))}
        </ul>
      )}
      {add && (
        <form className="inline-form" onSubmit={handleInstall}>
          <select value={scriptId} onChange={(e) => setScriptId(e.target.value)}>
            <option value="">alege un script</option>
            {candidates.map((script) => (
              <option key={script.id} value={script.id}>
                {script.is_active ? script.name : `${script.name} (inactiv)`}
              </option>
            ))}
          </select>
          <button type="submit" disabled={busy || !scriptId}>Instaleaza</button>
        </form>
      )}
      <button onClick={onClose}>Inchide</button>
    </div>
  )
}

export default ScriptsBox
