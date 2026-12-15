export const methods = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'] // Métodos disponibles.
export const defaults = {
  lang: navigator.language.startsWith('en') ? 'en' : 'es',
  theme: 'auto',
  stack: false,
  side: 252,
  ratio: 50,
  font: 14,
  wrap: true,
  lines: true,
  indent: 2,
  scale: 100,
  timeout: 30,
  max: 10,
  hops: 10,
  stop: false,
  cookies: false,
  private: false,
  restore: true,
} // Preferencias iniciales.
export type Settings = typeof defaults // Reutilizamos el tipo de las preferencias.
export type Row = { key: string; value: string; on: boolean } // Cada fila puede desactivarse.
export type Result = {
  status: string
  code: number
  protocol: string
  type: string
  ms: number
  size: number
  headers: Record<string, string[]>
  redirects: { From: string; To: string; StatusCode: number }[] | null
  body: string
  kind: string
  partial: boolean
  warning: boolean
} // Vista del motor.
export type Entry = {
  id: number
  date: string
  url: string
  method: string
  status: number
  size: number
  ms: number
} // Resumen local.
export function blank(p: Settings) {
  // Creamos una sesión independiente.
  return {
    id: crypto.randomUUID(),
    file: '',
    revision: '',
    name: '',
    method: 'GET',
    url: '',
    query: [] as Row[],
    headers: [] as Row[],
    mode: 'JSON',
    body: '',
    auth: 'None',
    user: '',
    secret: '',
    key: 'X-API-Key',
    cookie: '',
    timeout: p.timeout,
    max: p.max,
    hops: p.hops,
    stop: p.stop,
    cookies: p.cookies,
    private: p.private,
    section: 0,
    view: 0,
    format: 'Pretty',
    busy: false,
    error: '',
    run: '',
    res: null as Result | null,
    saved: '',
    external: false,
  } // Definimos los valores de una pestaña.
}
export type Tab = ReturnType<typeof blank> // Tipamos los editores.
export function rows(lines: string[], separator: string) {
  // Reconstruimos pares desde el formato de terminal.
  return lines.map((line) => {
    // Conservamos los separadores del valor.
    const i = line.indexOf(separator) // Buscamos la primera aparición.
    return { on: true, key: line.slice(0, i).trim(), value: line.slice(i + 1).trim() } // Activamos cada fila.
  })
}
export function serialize(t: Tab) {
  // Detectamos ediciones sin incluir la respuesta.
  const {
    method,
    url,
    headers,
    query,
    mode,
    body,
    auth,
    user,
    secret,
    key,
    cookie,
    timeout,
    max,
    hops,
    stop,
    cookies,
    private: priv,
  } = t // Campos editables.
  return JSON.stringify({
    method,
    url,
    headers,
    query,
    mode,
    body,
    auth,
    user,
    secret,
    key,
    cookie,
    timeout,
    max,
    hops,
    stop,
    cookies,
    priv,
  }) // Mantenemos esta comparación solo en memoria.
}
export function template(t: Tab, persist = false) {
  // Convertimos filas visuales a la estructura de Go.
  const headers = t.headers.filter((r) => r.on && r.key).map((r) => r.key + ': ' + r.value) // Cabeceras habilitadas.
  const query = t.query.filter((r) => r.on && r.key).map((r) => r.key + '=' + r.value) // Parámetros activos.
  const type: Record<string, string> = {
    JSON: 'application/json',
    XML: 'application/xml',
    Text: 'text/plain',
    Form: 'application/x-www-form-urlencoded',
  } // Formatos compatibles.
  const body =
    t.mode === 'None' ? '' : t.mode === 'Form' ? new URLSearchParams(t.body).toString() : t.body // Omitimos el cuerpo desactivado.
  if (body && type[t.mode] && !headers.some((h) => /^content-type:/i.test(h)))
    headers.push('Content-Type: ' + type[t.mode]) // Completamos el tipo.
  if (!persist && t.cookie) headers.push('Cookie: ' + t.cookie) // Cookies temporales.
  if (!persist && t.auth === 'Bearer') headers.push('Authorization: Bearer ' + t.secret) // Añadimos la autorización activa.
  if (!persist && t.auth === 'Key') headers.push(t.key + ': ' + t.secret) // Clave por cabecera.
  if (!persist && t.auth === 'Query') query.push(t.key + '=' + t.secret) // Clave por parámetro.
  return {
    method: t.method,
    url: t.url,
    headers,
    query,
    body,
    basic: !persist && t.auth === 'Basic' ? t.user + ':' + t.secret : '',
  } // Mantenemos compatibilidad con la CLI.
}
export function input(t: Tab, values: Record<string, string>) {
  // Construimos el contrato de Wails.
  return {
    ID: t.run,
    Tab: t.id,
    Template: template(t),
    Values: values,
    Timeout: t.timeout,
    Max: t.max,
    Hops: t.hops,
    Stop: t.stop,
    Cookies: t.cookies,
    Private: t.private,
    Basic: '',
  } // Incluimos secretos solo en el envío.
}
export type Bridge = {
  Settings?(): Promise<string>
  SaveSettings?(data: string): Promise<void>
  Ready(): Promise<string>
  Quit(): void
  Workspace(choose: boolean): Promise<string>
  List(): Promise<string[]>
  Index?(): Promise<Record<string, { method: string; url: string }>> // Ventana y carpeta.
  Read(path: string): Promise<[string, string]>
  Write(path: string, data: string, rev: string): Promise<string>
  Manage(action: string, path: string, dest: string): Promise<void> // Archivos.
  Send(data: ReturnType<typeof input>): Promise<Result>
  Preview(data: ReturnType<typeof input>): Promise<string>
  Cancel(id: string): void
  Release(id: string): void
  Body(id: string): Promise<string>
  Download(id: string): Promise<void>
  ClearCookies(id: string): void // Motor.
  History(filter: string, limit: number): Promise<Entry[]>
  DeleteHistory(id: number): Promise<void> // SQLite.
}
declare global {
  interface Window {
    go?: { main: { App: Bridge } }
    runtime?: {
      EventsOn(name: string, fn: () => void): void
      ClipboardSetText(text: string): Promise<boolean>
    }
  }
} // Tipamos el puente inyectado por Wails.
export const api = window.go?.main.App // En navegador las pruebas inyectan su propio adaptador.
