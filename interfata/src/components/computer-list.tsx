//ne defenim o functie prin care afisam informatiile necesare mai multor calculatoare
import type { Computer } from '../types.ts'
import ComputerInfo from './computer-info.tsx'


interface ComputerListProps {
  computers: Computer[]
  busy: boolean
  onShowScripts: (computer: Computer) => void
  onDelete: (computer: Computer) => void
    onShowMaintainers: (computer: Computer) => void          

}
function ComputerList({ computers, busy, onShowScripts, onShowMaintainers ,onDelete }: ComputerListProps) {
  if (computers.length === 0) return <p>Niciun calculator.</p>

  return (
    <table>
      <thead>
        <tr>
          <th>IP</th>
          <th>Hostname</th>
          <th>Scripturi</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        {computers.map((computer) => (
          <ComputerInfo
            key={computer.id}
            computer={computer}
            busy={busy}
            onShowScripts={onShowScripts}
            onShowMaintainers={onShowMaintainers}
            onDelete={onDelete}
          />
        ))}
      </tbody>
    </table>
  )
}
export default ComputerList