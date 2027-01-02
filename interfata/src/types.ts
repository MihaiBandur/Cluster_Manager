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
    users?: Link // admin: link pentru admin in care vede users pentru un calculator
    edit?: Link // admin poate modifica un calculator
    delete?: Link // admin poate sterge un calculator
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
    script?: Link // poti sa vezi prezenta unui script printr-un calculator sau cluster
    edit?: Link // admin; poate modifica un script 
    delete?: Link // admin: dezinstalarea unui script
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

// Un cluster Scripturile lui sunt configuratia comuna a calculatoarelor din el.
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
    users?: Link // admin: poate sa vada utilizatori pe un cluster
    edit?: Link // admin: poate moddifica un cluster
    delete?: Link // admin: poate sterge un cluster
    run?: Link // maintainer: poate rula un task pe un clster
  }
}

//Tipuri de date ptr JOB-Status

//Ca sa vedem cum arata istoria task-urilor rulate pe calculaotorelr/clusterele noastre
export interface TaskSummary {
  id: string
  user_name: string
  target: { id: string; type: 'computer' | 'cluster' }
  state: 'pending' | 'active' | 'finished'
  status?: string // succeeded, failed, partial sau error; lipseste pana la finished
  _links: { self: Link; parent: Link }
}

// Rezultatul pe un calculator
export interface TaskResult {
  id_comp: string
  exit_code: number | null // null: scriptul a fost oprit (timeout) sau nu a pornit
  stdout: string
  stderr: string
  finished_at: string | null
}

// Un singur task, cu rezultatele:
export interface Task extends TaskSummary {
  id_script: string
  date?: string 
  message?: string
  results: TaskResult[]
}

// Mesajul primit prin WebSocket doar starea si link-ul self fara iesirea scriptului.
export interface TaskNotification {
  id: string
  state: TaskSummary['state']
  status?: string
  _links: { self: Link }
}
