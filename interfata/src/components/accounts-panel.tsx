//pagina in care adminul vede maintaineri si in care poate creea sau dezavtica contul unui maintaner
import { useEffect, useState } from 'react'
import type { SubmitEvent } from 'react'
import { auth, errorMessage, isUnauthenticated, roleName } from '../auth.ts'
import type { Session } from '../auth.ts'
import type { Account } from '../gen/auth_pb.js'

interface AccountsPanelProps {
  session: Session
  onUnauthenticated: () => void
}

function AccountsPanel({session, onUnauthenticated}: AccountsPanelProps){
    const [accounts, setAccounts] = useState<Account[] | null>(null) // null, deoarece poate  inca se incarca
    const [reload, setReload] = useState(0) // creste dupa fiecare modificare: lista se reciteste, nu exista o moficare 
    // facuta de user si de asta modificam la fiecare activare dezactivare
    const [newUsername, setNewUsername] = useState('')
    const [error, setError] = useState<string | null>(null)
    const [busy, setBusy] = useState(false)

    useEffect(()=>{
        let ignore = false
        auth.listUsers({
            token: session.token}).then((response)=>{
                if(!ignore) setAccounts(response.accounts)
            }).catch((e)=>{
        if(ignore) return
        if(isUnauthenticated(e)) onUnauthenticated()
        else setError(errorMessage(e))
        })
        return() =>{
            ignore = true
        }
    }, [session.token, reload, onUnauthenticated])
    
    const showError = (e: unknown) => {
    if (isUnauthenticated(e)) onUnauthenticated()
    else setError(errorMessage(e))
  }
   const handleCreate = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault()
    setError(null)
    setBusy(true)
    try {
      // Doar numele de utilizator; rolul este intotdeauna maintainer (SP 1.1, pct. 4).
      await auth.addAccount({ token: session.token, username: newUsername.trim() })
      setNewUsername('')
      setReload((r) => r + 1)
    } catch (err) {
      showError(err)
    } finally {
      setBusy(false)
    }
  }
    const handleDeactivate = async (username: string) => {
    if (!window.confirm(`Dezactivezi definitiv contul ${username}?`)) return
    setError(null)
    try {
      await auth.deactivateAccount({ token: session.token, username })
      setReload((r) => r + 1)
    } catch (err) {
      showError(err)
    }
  }
return (
    <section>
      <h2>Conturi</h2>
      <form className="inline-form" onSubmit={handleCreate}>
        <input placeholder="username nou" value={newUsername}
               onChange={(e) => setNewUsername(e.target.value)} />
        <button type="submit" disabled={busy || !newUsername.trim()}>Creeaza maintainer</button>
      </form>
      {error && <p className="error">{error}</p>}
      {accounts === null ? (
        <p>Se incarca...</p>
      ) : (
        <table>
          <thead>
            <tr>
              <th>Username</th>
              <th>Rol</th>
              <th>Stare</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {accounts.map((account) => (
              <tr key={account.uid}>
                <td>{account.username}</td>
                <td>{roleName(account.role)}</td>
                <td>{account.isActive ? 'activ' : 'inactiv'}</td>
                <td>                  {account.isActive && account.username !== session.username && (
                    <button onClick={() => handleDeactivate(account.username)}>Dezactiveaza</button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  )
}

export default AccountsPanel