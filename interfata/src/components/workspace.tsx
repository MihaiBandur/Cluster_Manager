import { useState } from 'react'
import { roleName } from '../auth.ts'
import type { Session } from '../auth.ts'
import { Role } from '../gen/auth_pb.js'
import { useNotifications } from '../notifications.ts'
import AccountsPanel from './accounts-panel.tsx'
import ClustersPanel from './clusters-panel.tsx'
import ComputersPanel from './computers-panel.tsx'
import NotificationsBar from './notifications-bar.tsx'
import ScriptsPanel from './scripts-panel.tsx'
import TasksPanel from './tasks-panel.tsx'

type Tab = 'computers' | 'clusters' | 'scripts' | 'tasks' | 'accounts'

interface WorkspaceProps {
  session: Session
  onLogout: () => void
  onUnauthenticated: () => void
}

// Tot ce vede un utilizator autentificat. App o randeaza cu key={session.token}: la un login nou
// starea (tabul, task-ul deschis, notificarile) porneste de la zero, iar la logout componenta
// dispare si cleanup-ul din useNotifications inchide WebSocket-ul (L6 2.2).
function Workspace({ session, onLogout, onUnauthenticated }: WorkspaceProps) {
  const [tab, setTab] = useState<Tab>('computers')
  const [taskHref, setTaskHref] = useState<string | null>(null)

  const isAdmin = session.role === Role.ADMIN
  const isMaintainer = session.role === Role.MAINTAINER
  // Notificarile sunt pentru task-urile lansate de maintainer; adminul nu lanseaza (L6 2.2).
  const notifications = useNotifications(session.token, isMaintainer, onUnauthenticated)

  // Din notificari, din lista sau dupa lansare (Location): deschide task-ul in tabul Task-uri.
  const openTask = (href: string) => {
    setTaskHref(href)
    setTab('tasks')
  }

  const panelProps = { session, onUnauthenticated }

  return (
    <>
      <header>
        <strong>Platforma cluster</strong>
        <span>
          {session.username} ({roleName(session.role)})
          <button onClick={onLogout}>Logout</button>
        </span>
      </header>
      <nav>
        <button disabled={tab === 'computers'} onClick={() => setTab('computers')}>Calculatoare</button>
        <button disabled={tab === 'clusters'} onClick={() => setTab('clusters')}>Clustere</button>
        <button disabled={tab === 'scripts'} onClick={() => setTab('scripts')}>Scripturi</button>
        <button disabled={tab === 'tasks'} onClick={() => setTab('tasks')}>Task-uri</button>
        {isAdmin && (
          <button disabled={tab === 'accounts'} onClick={() => setTab('accounts')}>Conturi</button>
        )}
      </nav>
      {notifications.state !== 'off' && <NotificationsBar notifications={notifications} onOpen={openTask} />}
      <main>
        {tab === 'computers' && <ComputersPanel {...panelProps} onOpenTask={openTask} />}
        {tab === 'clusters' && <ClustersPanel {...panelProps} onOpenTask={openTask} />}
        {tab === 'scripts' && <ScriptsPanel {...panelProps} />}
        {tab === 'tasks' && (
          <TasksPanel
            {...panelProps}
            version={notifications.version}
            openHref={taskHref}
            onOpen={setTaskHref}
            onClose={() => setTaskHref(null)}
          />
        )}
        {tab === 'accounts' && isAdmin && <AccountsPanel {...panelProps} />}
      </main>
    </>
  )
}

export default Workspace
