import { useState } from 'react'
import { clearSession, loadSession, logout } from './auth.ts'
import type { Session } from './auth.ts'
import LoginForm from './components/login-form.tsx'
import ActivateForm from './components/activate-form.tsx'
import Workspace from './components/workspace.tsx'

function App() {
  const [session, setSession] = useState<Session | null>(loadSession)
  const [page, setPage] = useState<'login' | 'activate'>('login')
  const [notice, setNotice] = useState<string | null>(null)

  if (!session) {
    if (page === 'activate') {
      return (
        <ActivateForm
          onActivated={(username) => {
            setNotice(`Contul ${username} a fost activat. Te poti autentifica.`)
            setPage('login')
          }}
          onCancel={() => setPage('login')}
        />
      )
    }
    return (
      <LoginForm
        notice={notice}
        onLogin={(newSession) => {
          setNotice(null)
          setSession(newSession)
        }}
        onShowActivate={() => {
          setNotice(null)
          setPage('activate')
        }}
      />
    )
  }

  const handleLogout = async () => {
    await logout(session.token)
    setSession(null)
  }

  // Serverul a respins token-ul (expirat sau distrus): inapoi la login.
  const handleUnauthenticated = () => {
    clearSession()
    setSession(null)
    setNotice('Sesiunea a expirat. Autentifica-te din nou.')
  }

  // key: alt token = alta sesiune -> Workspace nou, cu starea de la zero ("Resetting state with a key").
  return (
    <Workspace
      key={session.token}
      session={session}
      onLogout={handleLogout}
      onUnauthenticated={handleUnauthenticated}
    />
  )
}

export default App
