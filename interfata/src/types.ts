import type { Link } from './api.ts'


export interface Computer {
  id: string
  IP: string
  hostname?: string
  id_script: string[]
  id_users: string[]
  _links: {
    self: Link
    parent: Link
    scripts: Link
    users?: Link // admin
    edit?: Link // admin
    delete?: Link // admin
  }
}

export interface Script {
  id: string
  name: string
  store_path: string
  store_comp: string
  is_active: boolean
  _links: {
    self: Link
    parent: Link
    script?: Link // in /computers/{id}/scripts si /clusters/{id}/scripts: legatura catre /scripts/{id}
    edit?: Link // admin
    delete?: Link // admin; in sub-colectii inseamna revocarea (dezinstalarea)
    run?: Link // maintainer: lansarea unui task
  }
}

export interface User {
  id: string
  id_user_grpc: string
  userName: string
  id_comp_clust: { id: string; tip: string }[]
  _links: {
    self: Link
    parent: Link
    user?: Link 
    edit?: Link
    delete?: Link 
  }
}

// Un cluster (SP, Tabelul 4). Scripturile lui sunt configuratia comuna a calculatoarelor din el.
export interface Cluster {
  id: string
  nume: string
  id_comp: string[]
  id_users: string[]
  _links: {
    self: Link
    parent: Link
    computers: Link
    scripts: Link
    users?: Link // admin
    edit?: Link // admin
    delete?: Link // admin
    run?: Link // maintainer: sablon POST .../scripts/{scriptId}/tasks
  }
}

// ---------- Job Status Service (SP 1.4) ----------

// Un task din lista (fara results): GET /api/status/tasks.
export interface TaskSummary {
  id: string
  user_name: string
  target: { id: string; type: 'computer' | 'cluster' }
  state: 'pending' | 'active' | 'finished'
  status?: string // succeeded, failed, partial sau error; lipseste pana la finished
  _links: { self: Link; parent: Link }
}

// Rezultatul pe un calculator tinta, scris de executor (SP, Tabelul 6).
export interface TaskResult {
  id_comp: string
  IP: string
  hostname?: string
  status: string
  exit_code: number | null // null: scriptul a fost oprit (timeout) sau nu a pornit
  stdout: string
  stderr: string
  output_truncated: boolean
  finished_at: string | null
}

// Un singur task, cu rezultatele: GET pe link-ul self (sau pe Location de la lansare).
export interface Task extends TaskSummary {
  id_script: string
  date?: string // ultima schimbare a starii (scrisa de JMS la creare, apoi de executor)
  message?: string
  results: TaskResult[]
}

// Mesajul primit prin WebSocket: doar starea si link-ul self (SP 1.4), fara iesirea scriptului.
export interface TaskNotification {
  id: string
  state: TaskSummary['state']
  status?: string
  _links: { self: Link }
}
