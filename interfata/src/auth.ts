// partea de autentificare din javascript cu interfata 

import { createClient, ConnectError, Code } from '@connectrpc/connect'
import { createGrpcWebTransport } from '@connectrpc/connect-web'
import { Auth, Role } from './gen/auth_pb.js'
import { AUTH_URL } from './config.ts'



const transport = createGrpcWebTransport({ baseUrl: AUTH_URL })

export const auth = createClient(Auth, transport)

const TOKEN_KEY = 'pos.token'
const USERNAME_KEY = 'pos.username'

export interface Session {
  token: string
  username: string
  role: Role
}

export function errorMessage(e: unknown): string{
    return ConnectError.from(e).rawMessage
}

export function isUnauthenticated(e: unknown): boolean {
  return ConnectError.from(e).code === Code.Unauthenticated
}

export function roleName(role: Role): string {
  return role === Role.ADMIN ? 'administrator' : 'maintainer'
}


function readClaims(token: string): {role: Role, exp: number}{
      const payload = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
      return JSON.parse(atob(payload))
}

export async function login(username:string, password: string): Promise<Session> {
const { token } = await auth.login({ username, password })
  sessionStorage.setItem(TOKEN_KEY, token)
  sessionStorage.setItem(USERNAME_KEY, username)
  return { token, username, role: readClaims(token).role }
}

export function loadSession(): Session | null{
    const token = sessionStorage.getItem(TOKEN_KEY)
    const username = sessionStorage.getItem(USERNAME_KEY)
    if(token && username){
        try{
            const {role, exp} = readClaims(token)
            if(exp * 1000 >   Date.now()) return {token, username, role}
        }catch{
            // token invalid 

        }
    }
    clearSession()
    return null
}

export function clearSession() {
  sessionStorage.removeItem(TOKEN_KEY)
  sessionStorage.removeItem(USERNAME_KEY)
}

export async function logout(token: string){
    clearSession()
    try{    
        await auth.destroyToken({token})
    }catch(e){
            console.warn('Token-ul nu a putut fi invalidat pe server:', errorMessage(e))
    }
}