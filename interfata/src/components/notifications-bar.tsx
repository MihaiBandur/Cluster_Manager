import type { Notifications } from '../notifications.ts'

interface NotificationsBarProps {
  notifications: Notifications
  onOpen: (href: string) => void // Detalii: GET pe self-ul din notificare
}

const LABELS = {
  off: '',
  connecting: 'se conecteaza...',
  open: 'conectat',
  closed: 'deconectat',
}

const SHOWN = 5

// Starea conexiunii WebSocket si ultimele notificari. O notificare are doar starea si link-ul
// self (SP 1.4): pentru stdout/stderr se deschide task-ul.
function NotificationsBar({ notifications, onOpen }: NotificationsBarProps) {
  const { state, items, error, reconnect } = notifications

  return (
    <aside className="notifications">
      <span>
        Notificari: <strong>{LABELS[state]}</strong>
        {error && <span className="error"> ({error})</span>}
        {state === 'closed' && <button onClick={reconnect}>Reconecteaza</button>}
      </span>
      {items.slice(0, SHOWN).map((n) => (
        <span key={n.id}>
          Task ...{n.id.slice(-8)}: {n.state}
          {n.status && <> (<span className={n.status}>{n.status}</span>)</>}{' '}
          <button className="link" onClick={() => onOpen(n._links.self.href)}>Detalii</button>
        </span>
      ))}
    </aside>
  )
}

export default NotificationsBar
