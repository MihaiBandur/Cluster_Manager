import { useEffect, useState } from 'react'
import type { SubmitEvent } from 'react'
import { ConnectError } from '@connectrpc/connect'
import { expand, getAll, getJson, isUnauthorized, messageOf, send } from '../api.ts'
import type { Collection } from '../api.ts'
import { auth, errorMessage, isUnauthenticated } from '../auth.ts'
import type { Session } from '../auth.ts'
import { Role } from '../gen/auth_pb.js'
import type { Account } from '../gen/auth_pb.js'
import type { User } from '../types.ts'

interface MaintainersBoxProps {
  title: string 
  usersHref: string 
  session: Session
  onChanged: () => void 
  onClose: () => void
  onUnauthenticated: () => void
}

const USERS = '/api/manager/users'

function isSessionOver(e: unknown): boolean {
  return isUnauthorized(e) || isUnauthenticated(e)
}

function describe(e: unknown): string {
  return e instanceof ConnectError ? errorMessage(e) : messageOf(e)
}


async function jmsUserId(uid: string, token: string): Promise<string> {
  const users = await getAll<User>(`${USERS}?items_per_page=100`, token)
  const existing = users.find((user) => user.id_user_grpc === uid)
  if (existing) return existing.id

  const response = await send({ href: USERS, type: 'POST' }, token, { id_user_grpc: uid })
  const created: User = await response.json()
  return created.id
}

function MaintainersBox({ title, usersHref, session, onChanged, onClose, onUnauthenticated }: MaintainersBoxProps) {
  const [page, setPage] = useState<Collection<User> | null>(null) // cine e asignat (JMS)
  const [accounts, setAccounts] = useState<Account[]>([]) // conturile din A&A
  const [reload, setReload] = useState(0)
  const [uid, setUid] = useState('') 
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    let ignore = false
    Promise.all([
      getJson<Collection<User>>(`${usersHref}?items_per_page=100`, session.token),
      auth.listUsers({ token: session.token }),
    ])
      .then(([assigned, response]) => {
        if (ignore) return
        setPage(assigned)
        setAccounts(response.accounts)
      })
      .catch((e) => {
        if (ignore) return
        if (isSessionOver(e)) onUnauthenticated()
        else setError(describe(e))
      })
    return () => {
      ignore = true
    }
  }, [usersHref, session.token, reload, onUnauthenticated])

  const add = page?._links.add 
  
  const assignedUids = new Set(page?.items.map((user) => user.id_user_grpc))
  const candidates = accounts.filter(
    (account) => account.role === Role.MAINTAINER && !assignedUids.has(account.uid),
  )

  const showError = (e: unknown) => {
    if (isSessionOver(e)) onUnauthenticated()
    else setError(describe(e))
  }

  const handleAssign = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!add || !uid) return
    setError(null)
    setBusy(true)
    try {
      const userId = await jmsUserId(uid, session.token)
      await send(expand(add, { userId }), session.token) 
      setUid('')
      setReload((r) => r + 1)
      onChanged()
    } catch (err) {
      showError(err)
    } finally {
      setBusy(false)
    }
  }

  const handleRevoke = async (user: User) => {
    const remove = user._links.delete 
    if (!remove || !window.confirm(`Revoci maintainerul ${user.userName} de pe ${title}?`)) return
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
      <h3>Maintaineri pe {title}</h3>
      {error && <p className="error">{error}</p>}
      {page === null ? (
        <p>Se incarca...</p>
      ) : page.items.length === 0 ? (
        <p>Niciun maintainer asignat.</p>
      ) : (
        <ul>
          {page.items.map((user) => (
            <li key={user.id}>
              {user.userName}{' '}
              {user._links.delete && (
                <button disabled={busy} onClick={() => handleRevoke(user)}>Revoca</button>
              )}
            </li>
          ))}
        </ul>
      )}
      {add && (
        <form className="inline-form" onSubmit={handleAssign}>
          <select value={uid} onChange={(e) => setUid(e.target.value)}>
            <option value="">alege un maintainer</option>
            {candidates.map((account) => (
              <option key={account.uid} value={account.uid}>
                {account.isActive ? account.username : `${account.username} (inactiv)`}
              </option>
            ))}
          </select>
          <button type="submit" disabled={busy || !uid}>Asigneaza</button>
        </form>
      )}
      <button onClick={onClose}>Inchide</button>
    </div>
  )
}

export default MaintainersBox