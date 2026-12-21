import { useState } from 'react'
import type { SubmitEvent } from 'react'
import { auth, errorMessage } from '../auth.ts'

interface ActivateFormProps {
  onActivated: (username: string) => void
  onCancel: () => void
}

function ActivateForm({ onActivated, onCancel }: ActivateFormProps) {
    const [username, setUsername] = useState('')
    const [password, setPassword] = useState('')
    const [confirm, setConfirm] = useState('')
    const [error, setError] = useState<string | null>(null)
    const [busy, setBusy] = useState(false)

    const handleSubmit = async (e: SubmitEvent<HTMLFormElement>) =>{
        e.preventDefault()

        if(password !== confirm){
            setError('Parolele nu coincid')
            return
        }
        setError(null)
        setBusy(true)
        try{
            await auth.activateAccount({username, password})
            onActivated(username)
        }catch(err){
            setError(errorMessage(err))
        }finally{
            setBusy(false)
        }

    }
    return (
    <form className="card" onSubmit={handleSubmit}>
      <h2>Activare cont</h2>
      <label>
        Login name
        <input value={username} autoComplete="username"
               onChange={(e) => setUsername(e.target.value)} />
      </label>
      <label>
        Parola initiala
        <input type="password" value={password} autoComplete="new-password"
               onChange={(e) => setPassword(e.target.value)} />
      </label>
      <label>
        Confirmare parola
        <input type="password" value={confirm} autoComplete="new-password"
               onChange={(e) => setConfirm(e.target.value)} />
      </label>
      {error && <p className="error">{error}</p>}
      <button type="submit" disabled={busy || !username || !password || !confirm}>Activeaza</button>
      <p>
        <button type="button" className="link" onClick={onCancel}>Inapoi la login</button>
      </p>
    </form>
  )
}
export default ActivateForm