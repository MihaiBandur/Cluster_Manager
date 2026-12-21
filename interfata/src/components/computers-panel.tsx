import { useEffect, useState } from 'react'
import type { SubmitEvent } from 'react'
import { getJson, isUnauthorized, messageOf, send } from '../api.ts'
import type { Collection } from '../api.ts'
import type { Session } from '../auth.ts'
import type { Computer } from '../types.ts'
import ComputerList from './computer-list.tsx'
import MaintainersBox from './maintainers-box.tsx'
import ScriptsBox from './scripts-box.tsx'

interface ComputersPanelProps {
  session: Session
  onOpenTask: (href: string) => void
  onUnauthenticated: () => void
}

const FIRST_PAGE = '/api/manager/computers?page=1&items_per_page=10'

// Caseta deschisa sub tabel: scripturile sau maintainerii unui calculator (una singura odata).
interface OpenBox {
  computer: Computer
  box: 'scripts' | 'maintainers'
}

function ComputersPanel({ session, onOpenTask, onUnauthenticated }: ComputersPanelProps) {
    const [pageHref, setPageHref] = useState(FIRST_PAGE) // pagina curenta, aleasa din _links
    const [page, setPage] = useState<Collection<Computer> | null>(null)
    const [reload, setReload] = useState(0)
    const [ip, setIp] = useState('')
    const [hostname, setHostname] = useState('')
    const [open, setOpen] = useState<OpenBox | null>(null)
    const [error, setError] = useState<string | null>(null)
    const [busy, setBusy] = useState(false)

  useEffect(() => {
    let ignore = false
    getJson<Collection<Computer>>(pageHref, session.token)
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

  const handleCreate = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!create) return
    const body: { IP: string; hostname?: string } = { IP: ip.trim() }
    if (hostname.trim()) body.hostname = hostname.trim()
    setError(null)
    setBusy(true)
    try {
      await send(create, session.token, body)
      setIp('')
      setHostname('')
      setReload((r) => r + 1)
    } catch (err) {
      showError(err)
    } finally {
      setBusy(false)
    }
  }

  const handleDelete = async (computer: Computer) => {
    const remove = computer._links.delete
    if (!remove || !window.confirm(`Stergi calculatorul ${computer.IP}?`)) return
    setError(null)
    setBusy(true)
    try {
      await send(remove, session.token)
      if (open?.computer.id === computer.id) setOpen(null)
      setReload((r) => r + 1)
    } catch (err) {
      showError(err)
    } finally {
      setBusy(false)
    }
  }

  const openBox = (computer: Computer, box: OpenBox['box']) => {
    setError(null)
    setOpen({ computer, box })
  }

  const title = open ? (open.computer.hostname ?? open.computer.IP) : ''
  const usersLink = open?.computer._links.users

  return (
    <section>
      <h2>Calculatoare</h2>
      {create && (
        <form className="inline-form" onSubmit={handleCreate}>
          <input placeholder="IP, ex. 10.89.0.11" value={ip} onChange={(e) => setIp(e.target.value)} />
          <input placeholder="hostname (optional)" value={hostname}
                 onChange={(e) => setHostname(e.target.value)} />
          <button type="submit" disabled={busy || !ip.trim()}>Adauga calculator</button>
        </form>
      )}
      {error && <p className="error">{error}</p>}
      {page === null ? (
        <p>Se incarca...</p>
      ) : (
        <>
            <ComputerList computers={page.items} busy={busy}
                onShowScripts={(computer) => openBox(computer, 'scripts')}
                onShowMaintainers={(computer) => openBox(computer, 'maintainers')}
                onDelete={handleDelete} />
          <p className="pager">
            {prev && <button onClick={() => setPageHref(prev.href)}>Inapoi</button>}
            <span>Pagina {page.page} (total: {page.total_items})</span>
            {next && <button onClick={() => setPageHref(next.href)}>Inainte</button>}
          </p>
        </>
      )}
      {/* key: alt calculator sau alta caseta -> React creeaza o componenta noua, cu starea de la zero. */}
      {open?.box === 'scripts' && (
        <ScriptsBox
          key={`${open.computer.id}-scripts`}
          title={title}
          scriptsHref={open.computer._links.scripts.href}
          session={session}
          onChanged={() => setReload((r) => r + 1)}
          onClose={() => setOpen(null)}
          onOpenTask={onOpenTask}
          onUnauthenticated={onUnauthenticated}
        />
      )}
      {open?.box === 'maintainers' && usersLink && (
        <MaintainersBox
          key={`${open.computer.id}-maintainers`}
          title={title}
          usersHref={usersLink.href}
          session={session}
          onChanged={() => setReload((r) => r + 1)}
          onClose={() => setOpen(null)}
          onUnauthenticated={onUnauthenticated}
        />
      )}
    </section>
  )
}

export default ComputersPanel
