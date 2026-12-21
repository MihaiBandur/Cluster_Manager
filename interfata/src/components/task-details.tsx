import { useEffect, useState } from 'react'
import { getJson, isUnauthorized, messageOf } from '../api.ts'
import type { Session } from '../auth.ts'
import { STATUS_URL } from '../config.ts'
import type { Task } from '../types.ts'
import type { Names } from './tasks-panel.tsx'

interface TaskDetailsProps {
  href: string // self-ul task-ului (din lista, din notificare sau din Location la lansare)
  session: Session
  names: Names
  version: number // notificarile primite: un task neterminat se reciteste
  onClose: () => void
  onUnauthenticated: () => void
}

function formatDate(value: string | null | undefined): string {
  return value ? new Date(value).toLocaleString('ro-RO') : '-'
}

// Un task cu rezultatele lui pe fiecare calculator tinta: exit code, stdout, stderr (L6 2.2).
// Notificarea spune doar ca s-a schimbat ceva; rezultatele le aducem cu GET (SP 1.4).
function TaskDetails({ href, session, names, version, onClose, onUnauthenticated }: TaskDetailsProps) {
  const [task, setTask] = useState<Task | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let ignore = false
    getJson<Task>(href, session.token, STATUS_URL)
      .then((data) => {
        if (!ignore) setTask(data)
      })
      .catch((e) => {
        if (ignore) return
        if (isUnauthorized(e)) onUnauthenticated()
        else setError(messageOf(e)) // ex. 403: task-ul altui maintainer
      })
    return () => {
      ignore = true
    }
  }, [href, session.token, version, onUnauthenticated])

  if (error) {
    return (
      <div className="details">
        <p className="error">{error}</p>
        <button onClick={onClose}>Inchide</button>
      </div>
    )
  }
  if (task === null) return <div className="details">Se incarca...</div>

  const targets = task.target.type === 'cluster' ? names.clusters : names.computers

  return (
    <div className="details wide">
      <h3>Task {task.id}</h3>
      <p>
        Script: <strong>{names.scripts.get(task.id_script) ?? task.id_script}</strong>
        <br />
        Tinta: {task.target.type === 'cluster' ? 'clusterul' : 'calculatorul'}{' '}
        {targets.get(task.target.id) ?? task.target.id}
        <br />
        Lansat de: {task.user_name || '-'}
        <br />
        Stare: <strong>{task.state}</strong>
        {task.status && <> - <strong className={task.status}>{task.status}</strong></>}
        {task.message && <> ({task.message})</>}
        <br />
        Ultima schimbare a starii: {formatDate(task.date)}
      </p>
      {task.results.length === 0 ? (
        <p>{task.state === 'finished' ? 'Fara rezultate.' : 'Rezultatele apar cand se termina rularea.'}</p>
      ) : (
        <table>
          <thead>
            <tr>
              <th>Calculator</th>
              <th>Status</th>
              <th>Exit code</th>
              <th>stdout</th>
              <th>stderr</th>
              <th>Terminat la</th>
            </tr>
          </thead>
          <tbody>
            {task.results.map((result) => (
              <tr key={result.id_comp}>
                <td>
                  {result.IP}
                  {result.hostname && <> ({result.hostname})</>}
                </td>
                <td className={result.status}>{result.status}</td>
                <td>{result.exit_code ?? '-'}</td>
                <td>
                  <pre>{result.stdout}</pre>
                  {result.output_truncated && <small>iesire trunchiata</small>}
                </td>
                <td>
                  <pre>{result.stderr}</pre>
                </td>
                <td>{formatDate(result.finished_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <button onClick={onClose}>Inchide</button>
    </div>
  )
}

export default TaskDetails
