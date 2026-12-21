import { useEffect, useState } from 'react'
import { getAll, getJson, isUnauthorized, messageOf } from '../api.ts'
import type { Collection } from '../api.ts'
import type { Session } from '../auth.ts'
import { STATUS_URL } from '../config.ts'
import type { Cluster, Computer, Script, TaskSummary } from '../types.ts'
import TaskDetails from './task-details.tsx'

// Job Status stie doar id-uri (target.id, id_script); numele le luam din JMS.
export interface Names {
  computers: Map<string, string>
  clusters: Map<string, string>
  scripts: Map<string, string>
}

const NO_NAMES: Names = { computers: new Map(), clusters: new Map(), scripts: new Map() }
const ALL = '?items_per_page=100'

// Prima pagina, cu filtrul de stare ca parametru de cerere (GET /tasks?state=...).
// Mai departe mergem doar pe link-urile prev/next, care pastreaza filtrul.
function firstPage(state: string): string {
  const query = new URLSearchParams({ page: '1', items_per_page: '10' })
  if (state) query.set('state', state)
  return `/api/status/tasks?${query}`
}

interface TasksPanelProps {
  session: Session
  version: number // notificarile primite (maintainer): lista se reciteste
  openHref: string | null // task-ul deschis sub tabel
  onOpen: (href: string) => void
  onClose: () => void
  onUnauthenticated: () => void
}

// Task-urile (L6 2.2): maintainerul isi vede istoricul, adminul vede toate task-urile.
// Filtrarea pe utilizator o face serverul, dupa token, nu interfata.
function TasksPanel({ session, version, openHref, onOpen, onClose, onUnauthenticated }: TasksPanelProps) {
  const [filter, setFilter] = useState('')
  const [pageHref, setPageHref] = useState(firstPage(''))
  const [page, setPage] = useState<Collection<TaskSummary> | null>(null)
  const [names, setNames] = useState<Names>(NO_NAMES)
  const [reload, setReload] = useState(0)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let ignore = false
    Promise.all([
      getAll<Computer>(`/api/manager/computers${ALL}`, session.token),
      getAll<Cluster>(`/api/manager/clusters${ALL}`, session.token),
      getAll<Script>(`/api/manager/scripts${ALL}`, session.token),
    ])
      .then(([computers, clusters, scripts]) => {
        if (ignore) return
        setNames({
          computers: new Map(computers.map((c) => [c.id, c.hostname ? `${c.IP} (${c.hostname})` : c.IP])),
          clusters: new Map(clusters.map((c) => [c.id, c.nume])),
          scripts: new Map(scripts.map((s) => [s.id, s.name])),
        })
      })
      .catch((e) => {
        // Fara JMS raman id-urile; task-urile vin oricum din Job Status.
        if (!ignore && isUnauthorized(e)) onUnauthenticated()
      })
    return () => {
      ignore = true
    }
  }, [session.token, onUnauthenticated])

  useEffect(() => {
    let ignore = false
    getJson<Collection<TaskSummary>>(pageHref, session.token, STATUS_URL)
      .then((data) => {
        if (ignore) return
        setPage(data)
        setError(null)
      })
      .catch((e) => {
        if (ignore) return
        if (isUnauthorized(e)) onUnauthenticated()
        else setError(messageOf(e))
      })
    return () => {
      ignore = true
    }
  }, [pageHref, session.token, version, reload, onUnauthenticated])

  const prev = page?._links.prev
  const next = page?._links.next

  const targetName = (task: TaskSummary) => {
    const known = task.target.type === 'cluster' ? names.clusters : names.computers
    return known.get(task.target.id) ?? task.target.id
  }

  return (
    <section>
      <h2>Task-uri</h2>
      <p className="inline-form">
        <select
          value={filter}
          onChange={(e) => {
            setFilter(e.target.value)
            setPageHref(firstPage(e.target.value))
          }}
        >
          <option value="">toate starile</option>
          <option value="pending">pending</option>
          <option value="active">active</option>
          <option value="finished">finished</option>
        </select>
        <button onClick={() => setReload((r) => r + 1)}>Reincarca</button>
      </p>
      {error && <p className="error">{error}</p>}
      {page === null ? (
        <p>Se incarca...</p>
      ) : page.items.length === 0 ? (
        <p>Niciun task.</p>
      ) : (
        <>
          <table>
            <thead>
              <tr>
                <th>Task</th>
                <th>Utilizator</th>
                <th>Tinta</th>
                <th>Stare</th>
                <th>Status</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {page.items.map((task) => (
                <tr key={task.id}>
                  <td title={task.id}>...{task.id.slice(-8)}</td>
                  <td>{task.user_name || '-'}</td>
                  <td>
                    {task.target.type === 'cluster' ? 'cluster' : 'calculator'} {targetName(task)}
                  </td>
                  <td>{task.state}</td>
                  <td className={task.status}>{task.status ?? '-'}</td>
                  <td>
                    <button onClick={() => onOpen(task._links.self.href)}>Detalii</button>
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
      {/* key: alt task -> componenta noua, fara rezultatele celui de dinainte. */}
      {openHref && (
        <TaskDetails
          key={openHref}
          href={openHref}
          session={session}
          names={names}
          version={version}
          onClose={onClose}
          onUnauthenticated={onUnauthenticated}
        />
      )}
    </section>
  )
}

export default TasksPanel
