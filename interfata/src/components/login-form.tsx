//pagina de login a interfetei
import { useState } from 'react'
import type { SubmitEvent } from 'react'
import { errorMessage, login } from '../auth.ts'
import type { Session } from '../auth.ts'


interface LoginFormProps {
  notice: string | null
  onLogin: (session: Session) => void
  onShowActivate: () => void
}


function LoginForm({notice, onLogin, onShowActivate}:LoginFormProps){
    const [username, setUsername] = useState('')
    const [password, setPassword] = useState('')
    const [error, setError] = useState<string | null>(null)
    const [busy, setBusy] = useState(false)

    const handleSubmit = async(e: SubmitEvent<HTMLFormElement>) =>{
        e.preventDefault() // evenimentul de trimitere al formularului blocheaza browser-ul sa trimita formuluarul pana apesi tu login

        setError(null) // se sterge mesajul de eroare  de la cererea anterioaare
        setBusy(true)// marcheaza ca cerere este deja in curs deci nu putem trimite de mai multe ori daca apasam logoin pe pagina
        try{
            onLogin(await(login(username, password)))
        }catch(err){
            setError(errorMessage(err))
        }finally{
            setBusy(false)
        }
    }
    return (
    <form className="card" onSubmit={handleSubmit}>
      <h2>Autentificare</h2>
      {notice && <p className="notice">{notice}</p>}
      <label>
        Login name
        <input value={username}
               onChange={(e) => setUsername(e.target.value)} />
      </label>
      <label>
        Parola
        <input type="password" value={password}
               onChange={(e) => setPassword(e.target.value)} />
      </label>
      {error && <p className="error">{error}</p>}
      <button type="submit" disabled={busy || !username || !password}>Login</button>
      <p>
        Cont nou? <button type="button" className="link" onClick={onShowActivate}>Activeaza contul</button>
      </p>
    </form>
  )
}

export default LoginForm