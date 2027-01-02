// defenim o functie in care afisam inforamtiile depsre un calculator
import type { Computer } from '../types.ts'

interface ComputerInfoProps {
  computer: Computer
  busy: boolean
  onShowScripts: (computer: Computer) => void
  onShowMaintainers: (computer: Computer) => void
  onDelete: (computer: Computer) => void
}


function ComputerInfo({ computer, busy, onShowScripts, onShowMaintainers, onDelete }: ComputerInfoProps) {
  return (
    <tr>
      <td>{computer.IP}</td>
      <td>{computer.hostname ?? '-'}</td>
      <td>
        <button onClick={() => onShowScripts(computer)}>
          Scripturi ({computer.id_script.length})
        </button>
      </td>
      <td>
        {computer._links.users && (
          <button onClick={() => onShowMaintainers(computer)}>
            Maintaineri ({computer.id_users.length})
          </button>
        )}{' '}
        {computer._links.delete && (
          <button disabled={busy} onClick={() => onDelete(computer)}>
            Sterge
          </button>
        )}
      </td>
    </tr>
  )
}

export default ComputerInfo