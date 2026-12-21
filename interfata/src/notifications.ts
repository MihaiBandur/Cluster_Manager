import { useEffect, useEffectEvent, useState } from 'react'
import { isUnauthorized, messageOf, send } from './api.ts'
import type { Link } from './api.ts'
import { STATUS_URL } from './config.ts'
import type { TaskNotification } from './types.ts'

export type SocketState = 'off' | 'connecting' | 'open' | 'closed'

export interface Notifications {
  state: SocketState
  items: TaskNotification[] // ultima notificare a fiecarui task, cele mai noi primele
  version: number // creste la fiecare notificare si la fiecare (re)conectare
  error: string | null
  reconnect: () => void
}

// Raspunsul la POST /api/status/sessions: un token de unica folosinta, valabil un minut.
interface NotificationSession {
  token: string
  expires_at: string
  _links: { self: Link }
}

const SESSIONS: Link = { href: '/api/status/sessions', type: 'POST' }
const KEPT = 20

// Notificarile in timp real despre task-urile utilizatorului (L6 2.2, SP 1.4).
// Pasul 1: POST /sessions cu Bearer -> Job Status raspunde cu URI-ul sesiunii.
// Pasul 2: WebSocket pe acel URI. Browserul nu poate pune Authorization pe un WebSocket,
// de aceea identitatea e legata de URI-ul primit la pasul 1, nu trimisa la conectare.
// Conexiunea se inchide in cleanup: la logout Workspace dispare, deci si socket-ul.
export function useNotifications(token: string, enabled: boolean, onUnauthenticated: () => void): Notifications {
  // Starea initiala e calculata aici, nu setata in efect (fara setState sincron in efect).
  const [state, setState] = useState<SocketState>(enabled ? 'connecting' : 'off')
  const [items, setItems] = useState<TaskNotification[]>([])
  const [version, setVersion] = useState(0)
  const [error, setError] = useState<string | null>(null)
  const [attempt, setAttempt] = useState(0) // Reconecteaza -> efectul ruleaza din nou

  // Eveniment, nu dependenta: o functie noua primita de la App nu trebuie sa redeschida socket-ul
  // (react.dev, "Separating Events from Effects").
  const expired = useEffectEvent(onUnauthenticated)

  useEffect(() => {
    if (!enabled) return
    let ignore = false
    let socket: WebSocket | null = null

    send(SESSIONS, token, undefined, STATUS_URL)
      .then((response) => response.json())
      .then((session: NotificationSession) => {
        if (ignore) return
        // self e relativ la Job Status; ws/wss in loc de http/https (RFC 6455, 3).
        const url = new URL(session._links.self.href, STATUS_URL)
        url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
        socket = new WebSocket(url)
        socket.onopen = () => {
          setState('open')
          setVersion((v) => v + 1) // ce s-a schimbat cat eram deconectati se reciteste cu GET
        }
        socket.onmessage = (event) => {
          const notification: TaskNotification = JSON.parse(event.data)
          // Fiecare task apare o singura data, cu ultima lui stare, si urca primul in lista.
          setItems((list) => {
            const others = list.filter((n) => n.id !== notification.id)
            return [notification, ...others].slice(0, KEPT)
          })
          setVersion((v) => v + 1)
        }
        socket.onclose = (event) => {
          if (ignore) return // am inchis noi, in cleanup
          setState('closed')
          if (event.reason) setError(event.reason) // ex. 1013: prea multe notificari netrimise
        }
      })
      .catch((e) => {
        if (ignore) return
        if (isUnauthorized(e)) expired()
        else {
          setError(messageOf(e))
          setState('closed')
        }
      })

    return () => {
      ignore = true
      socket?.close()
    }
  }, [token, enabled, attempt])

  const reconnect = () => {
    setError(null)
    setState('connecting')
    setAttempt((a) => a + 1)
  }

  return { state, items, version, error, reconnect }
}
