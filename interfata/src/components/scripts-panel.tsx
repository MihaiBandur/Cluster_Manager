import { useEffect, useState } from 'react'
import type { SubmitEvent } from 'react'
import { getJson, isUnauthorized, messageOf, send } from '../api.ts'
import type { Collection } from '../api.ts'
import type { Session } from '../auth.ts'
import type { Script } from '../types.ts'

interface ScriptsPanelProps {
  session: Session
  onUnauthenticated: () => void
}

const FIRST_PAGE = '/api/manager/scripts?page=1&items_per_page=10'

// Datele din formularul de editare; store_path nu se editeaza (e fisierul salvat de server la upload).
interface Editing {
  script: Script
  name: string
  storeComp: string
  isActive: boolean
}

// Scripturile platformei (SP 1.3): oricine le vede; adminul le incarca (upload), le actualizeaza
// si le sterge. Butoanele apar dupa link-urile primite: create, edit, delete.
function ScriptsPanel({ session, onUnauthenticated }: ScriptsPanelProps) {
  const [pageHref, setPageHref] = useState(FIRST_PAGE)
  const [page, setPage] = useState<Collection<Script> | null>(null)
  const [reload, setReload] = useState(0)
  const [editing, setEditing] = useState<Editing | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    let ignore = false
    getJson<Collection<Script>>(pageHref, session.token)
      .then((data) => {
        if (!ignore) setPage(data)
      })
      .catch((e) => {
        if (ignore) return
        if (isUnauthorized(e)) onUnauthenticated()
        else setError(messageOf(e))
      })
    return () => {
      ignore = true
    }
  }, [pageHref, session.token, reload, onUnauthenticated])

  const create = page?._links.create
  const prev = page?._links.prev
  const next = page?._links.next

  const showError = (e: unknown) => {
    if (isUnauthorized(e)) onUnauthenticated()
    else setError(messageOf(e))
  }

  // Upload (SP 1.3: "functionalitate de tip file upload"): POST /scripts cu multipart/form-data.
  // Un <input type="file"> nu poate fi controlat de React (valoarea o alege doar utilizatorul),
  // asa ca citim tot formularul cu FormData, dupa atributele name ale campurilor.
  const handleUpload = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!create) return
    const form = e.currentTarget // dupa await, evenimentul nu mai are currentTarget
    const data = new FormData(form) // campurile: name, store_comp, is_active, file
    data.set('is_active', data.has('is_active') ? 'true' : 'false') // checkbox nebifat = camp lipsa
    setError(null)
    setBusy(true)
    try {
      await send(create, session.token, data)
      form.reset()
      setReload((r) => r + 1)
    } catch (err) {
      showError(err)
    } finally {
      setBusy(false)
    }
  }

  // PUT inlocuieste toata resursa (RFC 9110, 9.3.4), deci trimitem toate campurile,
  // inclusiv store_path, neschimbat.
  const handleSave = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault()
    const edit = editing?.script._links.edit
    if (!editing || !edit) return
    setError(null)
    setBusy(true)
    try {
      await send(edit, session.token, {
        name: editing.name.trim(),
        store_path: editing.script.store_path,
        store_comp: editing.storeComp.trim(),
        is_active: editing.isActive,
      })
      setEditing(null)
      setReload((r) => r + 1)
    } catch (err) {
      showError(err)
    } finally {
      setBusy(false)
    }
  }

  const handleDelete = async (script: Script) => {
    const remove = script._links.delete
    if (!remove || !window.confirm(`Stergi scriptul ${script.name}? Se revoca de pe toate calculatoarele.`)) return
    setError(null)
    setBusy(true)
    try {
      await send(remove, session.token)
      if (editing?.script.id === script.id) setEditing(null)
      setReload((r) => r + 1)
    } catch (err) {
      showError(err)
    } finally {
      setBusy(false)
    }
  }

  const startEdit = (script: Script) => {
    setError(null)
    setEditing({ script, name: script.name, storeComp: script.store_comp, isActive: script.is_active })
  }

  return (
    <section>
      <h2>Scripturi</h2>
      {create && (
        <form className="inline-form" onSubmit={handleUpload}>
          <input name="name" placeholder="nume" required />
          <input name="store_comp" placeholder="cale pe calculator, ex. /opt/scripts/salut.sh" size={36} required />
          <label>
            <input type="checkbox" name="is_active" defaultChecked /> activ
          </label>
          <input type="file" name="file" required />
          <button type="submit" disabled={busy}>Incarca script</button>
        </form>
      )}
      {error && <p className="error">{error}</p>}
      {page === null ? (
        <p>Se incarca...</p>
      ) : page.items.length === 0 ? (
        <p>Niciun script.</p>
      ) : (
        <>
          <table>
            <thead>
              <tr>
                <th>Nume</th>
                <th>Pe calculator</th>
                <th>Pe server</th>
                <th>Stare</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {page.items.map((script) => (
                <tr key={script.id}>
                  <td>{script.name}</td>
                  <td>{script.store_comp}</td>
                  <td>{script.store_path}</td>
                  <td>{script.is_active ? 'activ' : 'inactiv'}</td>
                  <td>
                    {script._links.edit && <button onClick={() => startEdit(script)}>Editeaza</button>}{' '}
                    {script._links.delete && (
                      <button disabled={busy} onClick={() => handleDelete(script)}>Sterge</button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <p className="pager">
            {prev && <button onClick={() => setPageHref(prev.href)}>Inapoi</button>}
            <span>Pagina {page.page} (total: {page.total_items})</span>
            {next && <button onClick={() => setPageHref(next.href)}>Inainte</button>}
          </p>
        </>
      )}
      {editing && (
        <form className="details" onSubmit={handleSave}>
          <h3>Editeaza {editing.script.name}</h3>
          <p>
            <input value={editing.name} placeholder="nume"
                   onChange={(e) => setEditing({ ...editing, name: e.target.value })} />{' '}
            <input value={editing.storeComp} placeholder="cale pe calculator" size={36}
                   onChange={(e) => setEditing({ ...editing, storeComp: e.target.value })} />{' '}
            <label>
              <input type="checkbox" checked={editing.isActive}
                     onChange={(e) => setEditing({ ...editing, isActive: e.target.checked })} /> activ
            </label>
          </p>
          <button type="submit" disabled={busy || !editing.name.trim()}>Salveaza</button>{' '}
          <button type="button" onClick={() => setEditing(null)}>Renunta</button>
        </form>
      )}
    </section>
  )
}

export default ScriptsPanel
