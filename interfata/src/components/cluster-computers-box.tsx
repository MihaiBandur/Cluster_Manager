import { useEffect, useState } from 'react'
import type { SubmitEvent } from 'react'
import { expand, getAll, getJson, isUnauthorized, messageOf, send } from '../api.ts'
import type { Collection, Link } from '../api.ts'
import type { Session } from '../auth.ts'
import type { Computer } from '../types.ts'

interface ClusterComputersBoxProps {
  title: string // numele clusterului
  computersHref: string // _links.computers al clusterului
  session: Session
  onChanged: () => void // dupa adaugare/scoatere: panoul isi reciteste lista
  onClose: () => void
  onUnauthenticated: () => void
}

// Un calculator vazut din cluster: aceleasi date, dar cu link-urile legaturii (self, computer,
// iar pentru admin delete, care il scoate din cluster fara sa-l stearga).
type Member = Omit<Computer, '_links'> & { _links: { self: Link; computer: Link; delete?: Link } }

const COMPUTERS = '/api/manager/computers?items_per_page=100'

// Calculatoarele unui cluster (SP 1.3): adaugare si eliminare. Regulile din SP 1.2 le verifica JMS:
// un calculator e intr-un singur cluster si intra doar cu aceleasi scripturi ca celelalte (altfel 409).
function ClusterComputersBox({ title, computersHref, session, onChanged, onClose, onUnauthenticated }: ClusterComputersBoxProps) {
  const [page, setPage] = useState<Collection<Member> | null>(null)
  const [all, setAll] = useState<Computer[]>([]) // toate calculatoarele, pentru lista de adaugare
  const [reload, setReload] = useState(0)
  const [computerId, setComputerId] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    let ignore = false
    getJson<Collection<Member>>(`${computersHref}?items_per_page=100`, session.token)
      .then(async (members) => {
        // Lista tuturor calculatoarelor ne trebuie doar daca avem voie sa adaugam (link-ul add).
        const computers = members._links.add ? await getAll<Computer>(COMPUTERS, session.token) : []
        if (ignore) return
        setPage(members)
        setAll(computers)
      })
      .catch((e) => {
        if (ignore) return
        if (isUnauthorized(e)) onUnauthenticated()
        else setError(messageOf(e))
      })
    return () => {
      ignore = true
    }
  }, [computersHref, session.token, reload, onUnauthenticated])

  const add = page?._links.add // sablonul PUT .../computers/{computerId}, doar pentru admin

  const memberIds = new Set(page?.items.map((computer) => computer.id))
  const candidates = all.filter((computer) => !memberIds.has(computer.id))

  const showError = (e: unknown) => {
    if (isUnauthorized(e)) onUnauthenticated()
    else setError(messageOf(e))
  }

  const handleAdd = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!add || !computerId) return
    setError(null)
    setBusy(true)
    try {
      await send(expand(add, { computerId }), session.token)
      setComputerId('')
      setReload((r) => r + 1)
      onChanged()
    } catch (err) {
      showError(err) // 409: e deja in alt cluster sau are alte scripturi decat clusterul
    } finally {
      setBusy(false)
    }
  }

  const handleRemove = async (computer: Member) => {
    const remove = computer._links.delete
    if (!remove || !window.confirm(`Scoti calculatorul ${computer.IP} din ${title}?`)) return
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

  return (
    <div className="details">
      <h3>Calculatoare in {title}</h3>
      {error && <p className="error">{error}</p>}
      {page === null ? (
        <p>Se incarca...</p>
      ) : page.items.length === 0 ? (
        <p>Niciun calculator in cluster.</p>
      ) : (
        <ul>
          {page.items.map((computer) => (
            <li key={computer.id}>
              {computer.IP}{computer.hostname && ` (${computer.hostname})`}{' '}
              {computer._links.delete && (
                <button disabled={busy} onClick={() => handleRemove(computer)}>Scoate</button>
              )}
            </li>
          ))}
        </ul>
      )}
      {add && (
        <form className="inline-form" onSubmit={handleAdd}>
          <select value={computerId} onChange={(e) => setComputerId(e.target.value)}>
            <option value="">alege un calculator</option>
            {candidates.map((computer) => (
              <option key={computer.id} value={computer.id}>
                {computer.hostname ? `${computer.IP} (${computer.hostname})` : computer.IP}
              </option>
            ))}
          </select>
          <button type="submit" disabled={busy || !computerId}>Adauga</button>
        </form>
      )}
      <button onClick={onClose}>Inchide</button>
    </div>
  )
}

export default ClusterComputersBox
