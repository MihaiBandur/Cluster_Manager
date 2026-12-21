import { useEffect, useState } from 'react'
import type { SubmitEvent } from 'react'
import { getJson, isUnauthorized, messageOf, send } from '../api.ts'
import type { Collection } from '../api.ts'
import type { Session } from '../auth.ts'
import type { Cluster } from '../types.ts'
import ClusterComputersBox from './cluster-computers-box.tsx'
import MaintainersBox from './maintainers-box.tsx'
import ScriptsBox from './scripts-box.tsx'

interface ClustersPanelProps {
  session: Session
  onOpenTask: (href: string) => void
  onUnauthenticated: () => void
}

const FIRST_PAGE = '/api/manager/clusters?page=1&items_per_page=10'

// Caseta deschisa sub tabel, pentru un cluster: calculatoarele, scripturile sau maintainerii lui.
interface OpenBox {
  cluster: Cluster
  box: 'computers' | 'scripts' | 'maintainers'
}

// Clusterele (SP 1.3): adminul le creeaza si le sterge, adauga/scoate calculatoare, instaleaza
// scripturi pe tot clusterul si asigneaza maintaineri; maintainerul vede doar clusterele lui.
function ClustersPanel({ session, onOpenTask, onUnauthenticated }: ClustersPanelProps) {
  const [pageHref, setPageHref] = useState(FIRST_PAGE)
  const [page, setPage] = useState<Collection<Cluster> | null>(null)
  const [reload, setReload] = useState(0)
  const [nume, setNume] = useState('')
  const [open, setOpen] = useState<OpenBox | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    let ignore = false
    getJson<Collection<Cluster>>(pageHref, session.token)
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
    setError(null)
    setBusy(true)
    try {
      await send(create, session.token, { nume: nume.trim() })
      setNume('')
      setReload((r) => r + 1)
    } catch (err) {
      showError(err) // ex. 409: exista deja un cluster cu acest nume
    } finally {
      setBusy(false)
    }
  }

  // Calculatoarele raman; doar nu mai fac parte din niciun cluster (cascada din JMS).
  const handleDelete = async (cluster: Cluster) => {
    const remove = cluster._links.delete
    if (!remove || !window.confirm(`Stergi clusterul ${cluster.nume}? Calculatoarele din el raman.`)) return
    setError(null)
    setBusy(true)
    try {
      await send(remove, session.token)
      if (open?.cluster.id === cluster.id) setOpen(null)
      setReload((r) => r + 1)
    } catch (err) {
      showError(err)
    } finally {
      setBusy(false)
    }
  }

  const openBox = (cluster: Cluster, box: OpenBox['box']) => {
    setError(null)
    setOpen({ cluster, box })
  }

  const usersLink = open?.cluster._links.users
  const boxProps = {
    session,
    onChanged: () => setReload((r) => r + 1),
    onClose: () => setOpen(null),
    onUnauthenticated,
  }

  return (
    <section>
      <h2>Clustere</h2>
      {create && (
        <form className="inline-form" onSubmit={handleCreate}>
          <input placeholder="nume cluster" value={nume} onChange={(e) => setNume(e.target.value)} />
          <button type="submit" disabled={busy || !nume.trim()}>Creeaza cluster</button>
        </form>
      )}
      {error && <p className="error">{error}</p>}
      {page === null ? (
        <p>Se incarca...</p>
      ) : page.items.length === 0 ? (
        <p>Niciun cluster.</p>
      ) : (
        <>
          <table>
            <thead>
              <tr>
                <th>Nume</th>
                <th>Calculatoare</th>
                <th>Scripturi</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {page.items.map((cluster) => (
                <tr key={cluster.id}>
                  <td>{cluster.nume}</td>
                  <td>
                    <button onClick={() => openBox(cluster, 'computers')}>
                      Calculatoare ({cluster.id_comp.length})
                    </button>
                  </td>
                  <td>
                    <button onClick={() => openBox(cluster, 'scripts')}>Scripturi</button>
                  </td>
                  <td>
                    {cluster._links.users && (
                      <button onClick={() => openBox(cluster, 'maintainers')}>
                        Maintaineri ({cluster.id_users.length})
                      </button>
                    )}{' '}
                    {cluster._links.delete && (
                      <button disabled={busy} onClick={() => handleDelete(cluster)}>Sterge</button>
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
      {/* key: alt cluster sau alta caseta -> React creeaza o componenta noua, cu starea de la zero. */}
      {open?.box === 'computers' && (
        <ClusterComputersBox key={`${open.cluster.id}-computers`} title={open.cluster.nume}
                             computersHref={open.cluster._links.computers.href} {...boxProps} />
      )}
      {open?.box === 'scripts' && (
        <ScriptsBox key={`${open.cluster.id}-scripts`} title={open.cluster.nume}
                    scriptsHref={open.cluster._links.scripts.href} onOpenTask={onOpenTask} {...boxProps} />
      )}
      {open?.box === 'maintainers' && usersLink && (
        <MaintainersBox key={`${open.cluster.id}-maintainers`} title={open.cluster.nume}
                        usersHref={usersLink.href} {...boxProps} />
      )}
    </section>
  )
}

export default ClustersPanel
