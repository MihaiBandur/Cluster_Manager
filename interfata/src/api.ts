import { MANAGER_URL } from './config.ts'


export interface Link {
  href: string
  type?: string
  templated?: boolean
}

export interface Collection<T> {
  items: T[]
  page: number
  items_per_page: number
  total_items: number
  _links: {
    self: Link
    first: Link
    last: Link
    parent: Link
    prev?: Link
    next?: Link
    create?: Link
    add?: Link // sub-colectii, doar admin: sablon PUT .../{id} (ex. instalarea unui script)
    cluster?: Link // /computers/{id}/scripts, doar admin: calculatorul e intr-un cluster (SP 1.2)
  }
}

export class HttpError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

interface Problem {
  title: string
  detail?: string
  errors?: { field: string; message: string }[]
}

async function problemMessage(response: Response): Promise<string> {
  try {
    const problem: Problem = await response.json()
    const fields = (problem.errors ?? []).map((error) => `${error.field}: ${error.message}`)
    return [problem.detail ?? problem.title, ...fields].join(' ')
  } catch {
    return `HTTP ${response.status}` // raspuns fara corp JSON
  }
}

// Corpul e JSON sau, la upload, FormData (multipart/form-data). Pentru FormData nu punem noi
// Content-Type: il pune browserul, impreuna cu boundary-ul care separa campurile (RFC 7578).
// base: un link relativ e relativ la serviciul care l-a trimis (RFC 3986, 5.1) - JMS implicit,
// STATUS_URL pentru link-urile din Job Status Service.
async function call(href: string, token: string, method: string, body?: unknown, base = MANAGER_URL): Promise<Response> {
  const headers: Record<string, string> = {
    Accept: 'application/json',
    Authorization: `Bearer ${token}`,
  }
  const isForm = body instanceof FormData
  if (body !== undefined && !isForm) headers['Content-Type'] = 'application/json'

  const response = await fetch(new URL(href, base), {
    method,
    headers,
    body: body === undefined ? undefined : isForm ? body : JSON.stringify(body),
  })
  if (!response.ok) throw new HttpError(response.status, await problemMessage(response))
  return response
}

export async function getJson<T>(href: string, token: string, base = MANAGER_URL): Promise<T> {
  const response = await call(href, token, 'GET', undefined, base)
  return response.json()
}

export async function getAll<T>(href: string, token: string): Promise<T[]>{
  const items: T[] = []
  let next: string | undefined = href
  while(next){
    const page: Collection<T> = await getJson<Collection<T>>(next, token)
    items.push(...page.items)
    next = page._links.next?.href
  }
  return items
}

export function send(link: Link, token: string, body?: unknown, base = MANAGER_URL): Promise<Response> {
  return call(link.href, token, link.type ?? 'GET', body, base)
}

export function isUnauthorized(e: unknown): boolean {
  return e instanceof HttpError && e.status === 401
}

export function expand(link: Link, values: Record<string, string>): Link{
  const href = link.href.replace(/\{(\w+)\}/g, (_, name: string) => encodeURIComponent(values[name]))
  return { ...link, href, templated: false }
}
export function messageOf(e: unknown): string {
  if (e instanceof HttpError) return e.message
  if (e instanceof TypeError) return 'Serviciul nu poate fi contactat (oprit sau blocat de CORS).'
  return String(e)
}