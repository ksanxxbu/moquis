<script lang="ts">
  import { onMount, tick } from 'svelte' // Coordinamos interfaz y ventana.
  import {
    FolderOpen,
    History,
    SlidersHorizontal,
    Settings,
    Plus,
    X,
    Send,
    Square,
    Columns2,
    Rows2,
    PanelLeft,
    Save,
    Copy,
    Trash2,
    Search,
    Play,
    FilePlus,
    Braces,
    RotateCw,
    Ellipsis,
    Globe,
    KeyRound,
    FolderPlus,
    Menu,
  } from '@lucide/svelte' // Iconos locales.
  import {
    api,
    blank,
    defaults,
    input,
    methods,
    rows,
    serialize,
    template,
    type Tab,
    type Entry,
    type Row,
    type Settings as Prefs,
  } from './model' // Contrato compartido.
  import { format as indentJSON, applyEdits, parse, type ParseError } from 'jsonc-parser' // Conservamos precisión numérica.
  import Editor from './LazyEditor.svelte' // Editor de texto bajo demanda.
  import ResponsePanel from './ResponsePanel.svelte' // Visor de resultados.
  const restored = JSON.parse(localStorage.getItem('moquis-session') || '{}') // Leemos solo preferencias y rutas.
  let prefs = $state<Prefs>({ ...defaults, ...restored.prefs }) // Inicializamos las preferencias.
  let en = $derived(prefs.lang === 'en') // Elegimos idioma.
  import { es } from './i18n/es' // Diccionario español.
  import { english } from './i18n/en' // Traducciones inglesas.
  const tr = (key: keyof typeof es) => (en ? english[key] : es[key]) // Traducimos las etiquetas.
  function fresh() {
    const tab = blank(prefs)
    tab.saved = serialize(tab)
    return tab
  } // Una petición inicialmente limpia.
  const initial = fresh()
  let tabs = $state<Tab[]>([initial]) // Mantenemos borradores independientes.
  let selected = $state(initial.id) // Identificamos la pestaña visible.
  let t = $derived(tabs.find((x) => x.id === selected) ?? tabs[0]) // Mostramos la activa.
  let closed: Tab[] = [] // Recordamos solo referencias y borradores limpios.
  let metadata = $state<Record<string, { method: string; url: string }>>({}) // Índice para buscar peticiones.
  let side = $state(0),
    hidden = $state(false),
    filter = $state(''),
    workspace = $state(''),
    files = $state<string[]>([]),
    fold = $state<string[]>([]) // Explorador.
  let env = $state(''),
    envRev = $state(''),
    variables = $state<Row[]>([]),
    secrets = $state<Row[]>([]),
    envOriginal = $state('[]') // Entornos en memoria.
  let history = $state<Entry[]>([]),
    limit = $state(50),
    dialog = $state(''),
    notice = $state(''),
    version = $state('Moquis Desktop'),
    ready = $state(false) // Estado visual.
  let batchTab = $state(''),
    summary = $state<string[]>([]) // Seguimos cada envío del lote.
  let batch = $state<string[]>([]),
    running = $state(false),
    progress = $state(''),
    drag = '',
    resizing = $state(''),
    width = $state(1440) // Lotes y paneles.
  let urlField: HTMLInputElement,
    panels: HTMLElement,
    modal: HTMLDialogElement,
    searchField = $state<HTMLInputElement>() // Referencias de teclado.
  let stacked = $derived(prefs.stack || width - (hidden ? 0 : prefs.side) < 745) // Adaptamos el espacio.
  let sections = $derived([tr('params'), tr('headers'), tr('body'), 'Auth', tr('options')]) // Pestañas del editor.

  let nav = $derived([tr('collections'), tr('history'), tr('environments')]) // Navegación.
  let values = $derived(
    Object.fromEntries(
      [...variables, ...secrets].filter((x) => x.key && x.on).map((x) => [x.key, x.value]),
    ),
  ) // Priorizamos valores de sesión.
  let envDirty = $derived(JSON.stringify(variables) !== envOriginal) // Protegemos cambios de entorno.
  const dirty = (x: Tab) => serialize(x) !== x.saved // Detectamos cambios editables.
  const label = (x: Tab) =>
    x.name ||
    x.file
      .split('/')
      .pop()
      ?.replace(/\.json$/, '') ||
    tr('untitled') // Título compacto.
  const msg = (err: unknown) => {
    // Traducimos fallos del motor.
    const errors: Record<string, string> = {
      URL: tr('check_the_url'),
      CANCEL: tr('request_cancelled'),
      TIMEOUT: tr('request_timed_out'),
      NETWORK: tr('connection_failed_check_address_and_network'),
      SIZE: tr('response_too_large_adjust_the_limit'),
      REDIRECT: tr('too_many_redirects'),
      LIMITS: tr('check_request_limits'),
      CONFLICT: tr('file_changed_reload_or_save_a_copy'),
      JSON: tr('invalid_json'),
    } // Mensajes para ambas lenguas.
    return errors[String(err)] || String(err) // Conservamos el detalle de errores de archivo.
  }
  let timer: ReturnType<typeof setTimeout> // Ocultamos avisos temporales.
  function toast(message: unknown) {
    notice = msg(message)
    clearTimeout(timer)
    timer = setTimeout(() => (notice = ''), 4600)
  } // Avisamos sin bloquear.
  async function copy(text: string) {
    if (window.runtime) await window.runtime.ClipboardSetText(text)
    else await navigator.clipboard.writeText(text)
    toast(tr('copied'))
  } // Copiamos texto seleccionado.
  function add() {
    let item = fresh()
    tabs.push(item)
    selected = item.id
    tick().then(() => urlField.focus())
  } // Creamos una pestaña.
  function duplicate(x: Tab) {
    const item = JSON.parse(JSON.stringify(x))
    Object.assign(item, {
      id: crypto.randomUUID(),
      file: '',
      revision: '',
      res: null,
      busy: false,
      run: '',
      saved: '',
      name: label(x) + ' (2)',
    })
    tabs.push(item)
    selected = item.id
  } // Duplicamos el borrador.
  function show(name: string) {
    dialog = name
    modal.showModal()
  } // Abrimos un diálogo accesible.
  function dismiss() {
    modal.close()
    dialog = ''
  } // Restauramos el foco.
  function persist() {
    // Guardamos únicamente referencias y preferencias.
    localStorage.setItem(
      'moquis-session',
      JSON.stringify({
        prefs,
        workspace,
        env: prefs.restore ? env : '',
        active: t.file,
        files: prefs.restore ? tabs.map((x) => x.file).filter(Boolean) : [],
      }),
    ) // Excluimos cuerpos y secretos.
  }
  async function refresh() {
    if (workspace && api) {
      files = await api.List()
      metadata = (await api.Index?.()) || {}
    }
  } // Actualizamos el explorador.
  async function folder() {
    // Cambiamos de proyecto con confirmación.
    if (!api) return toast(tr('open_the_desktop_application'))
    if (workspace && !(await review())) return // Revisamos cambios.
    const path = await api.Workspace(true) // Solicitamos una carpeta nativa.
    if (!path) return // Conservamos la anterior.
    if (workspace && workspace !== path) {
      tabs.forEach(release)
      tabs = [fresh()]
      selected = tabs[0].id
      resetEnv()
      closed = []
    } // Separamos proyectos.
    workspace = path
    await refresh()
    persist() // Cargamos su contenido.
  }
  function resetEnv() {
    env = ''
    envRev = ''
    variables = []
    secrets = []
    envOriginal = '[]'
  } // Limpiamos valores temporales.
  async function loadEnv(path: string) {
    // Leemos variables de texto.
    if (envDirty && !confirm(tr('discard_environment_changes'))) return
    if (!path) {
      resetEnv()
      return
    }
    const [data, rev] = await api!.Read(path) // Leemos el JSON local.
    const obj = JSON.parse(data) // Convertimos el objeto.
    if (
      !obj ||
      Array.isArray(obj) ||
      typeof obj !== 'object' ||
      Object.values(obj).some((v) => typeof v !== 'string')
    )
      throw Error('JSON')
    variables = Object.entries(obj).map(([key, value]) => ({ key, value: String(value), on: true })) // Cargamos los valores editables.
    env = path
    envRev = rev
    secrets = []
    envOriginal = JSON.stringify(variables) // Registramos la versión.
  }
  function filename(name: string) {
    return name.endsWith('.json') ? name : name + '.json'
  } // Completamos la extensión.
  async function saveEnv(as = false) {
    // Guardamos variables públicas.
    const name = as || !env ? prompt(tr('environment_path'), 'env/local.json') : env
    if (!name || !api) return false
    const data = Object.fromEntries(
      variables.filter((r) => r.key && r.on).map((r) => [r.key, r.value]),
    ) // Excluimos secretos de sesión.
    envRev = await api.Write(filename(name), JSON.stringify(data, null, 2), as ? '' : envRev) // Guardamos con control de cambios.
    env = filename(name)
    envOriginal = JSON.stringify(variables)
    await refresh()
    return true
  }
  async function openFile(path: string, reload = false) {
    // Abrimos una petición compatible con la CLI.
    const old = tabs.find((x) => x.file === path) // Reutilizamos una pestaña existente.
    if (old && !reload) {
      selected = old.id
      return old
    }
    const [data, revision] = await api!.Read(path) // Leemos contenido y huella.
    const item = JSON.parse(data)
    if (!methods.includes(item?.method) || typeof item.url !== 'string') throw Error('JSON')
    if (
      [item.query ?? [], item.headers ?? []].some(
        (lines) => !Array.isArray(lines) || lines.some((v: unknown) => typeof v !== 'string'),
      ) ||
      typeof (item.body ?? '') !== 'string'
    )
      throw Error('JSON')
    for (const extra of [item.disabledHeaders, item.disabledQuery]) {
      // Comprobamos las filas opcionales.
      if (
        extra !== undefined &&
        (!Array.isArray(extra) ||
          extra.some(
            (r) => typeof r?.key !== 'string' || typeof r.value !== 'string' || r.on !== false,
          ))
      )
        throw Error('JSON')
    }
    if (item.basic !== undefined && typeof item.basic !== 'string') throw Error('JSON')
    const x = fresh() // Partimos de preferencias actuales.
    x.method = item.method
    x.url = item.url
    x.body = item.body || ''
    x.file = path
    x.revision = revision // Copiamos solo campos editables.
    x.headers = rows(item.headers || [], ':')
    x.query = rows(item.query || [], '=') // Recuperamos las filas activas.
    x.mode = item.mode || (!x.body || validJSON(x.body) ? 'JSON' : 'Text') // Reconocemos plantillas anteriores.
    x.headers.push(...(item.disabledHeaders || []))
    x.query.push(...(item.disabledQuery || [])) // Conservamos filas desactivadas.
    for (const k of ['timeout', 'max', 'hops', 'stop', 'cookies', 'private'] as const)
      if (typeof item[k] === typeof x[k]) Object.assign(x, { [k]: item[k] }) // Cargamos preferencias guardadas.
    if (item.mode && x.headers.at(-1)?.key.toLowerCase() === 'content-type' && item.autoContent)
      x.headers.pop() // Recalculamos el formato automático.
    if (item.basic) {
      x.auth = 'Basic'
      ;[x.user, x.secret] = item.basic.split(':')
    } // Recuperamos las referencias.
    x.saved = serialize(x) // Marcamos el estado original.
    if (old) {
      release(old)
      tabs[tabs.indexOf(old)] = x
    } else if (tabs.length === 1 && !t.file && !t.busy && !t.res && !dirty(t)) tabs = [x]
    else tabs.push(x) // Mostramos el documento.
    selected = x.id
    return tabs.find((tab) => tab.id === x.id)
  }
  const sensitive = (key: string) =>
    /authorization|cookie|token|api[-_]?key|password|secret/i.test(key) // Identificamos campos sensibles comunes.
  async function save(x: Tab, as = false) {
    // Guardamos una plantilla portátil.
    if (!workspace) await folder()
    if (!workspace || !x.url) return false
    const name =
      as || !x.file ? prompt(tr('request_path'), x.file || 'requests/request.json') : x.file
    if (!name) return false
    const safe = (r: Row) => !sensitive(r.key) || /^(?:Bearer )?\{\{\w+\}\}$/.test(r.value) // Guardamos referencias y omitimos credenciales directas.
    if (/:\/\/[^/]*@|[?&](token|key|password|api_key)=(?!\{\{)/i.test(x.url)) {
      toast(tr('use_variables_for_url_credentials'))
      return false
    }
    const reference = /^\{\{\w+\}\}$/ // Solo guardamos credenciales por referencia.
    const saveAuth = reference.test(x.secret) && (x.auth !== 'Basic' || reference.test(x.user)) // Revisamos ambos campos.
    const data = {
      ...template(
        { ...x, cookie: '', headers: x.headers.filter(safe), query: x.query.filter(safe) },
        !saveAuth,
      ),
      timeout: x.timeout,
      max: x.max,
      hops: x.hops,
      cookies: x.cookies,
      stop: x.stop,
      private: x.private,
      mode: x.mode,
      autoContent: !x.headers.some((h) => h.on && h.key.toLowerCase() === 'content-type'), // Conservamos el origen de la cabecera.
      disabledHeaders: x.headers.filter((r) => !r.on && safe(r)),
      disabledQuery: x.query.filter((r) => !r.on && safe(r)),
    } // Guardamos datos explícitos.
    try {
      x.revision = await api!.Write(
        filename(name),
        JSON.stringify(data, null, 2),
        as ? '' : x.revision,
      )
    } catch (e) {
      toast(e)
      return false
    }
    x.file = filename(name)
    x.saved = serialize(x)
    x.external = false
    await refresh()
    persist()
    toast(tr('saved_session_credentials_excluded'))
    return true
  }
  function release(x: Tab) {
    if (x.busy) api?.Cancel(x.run)
    if (x.run) api?.Release(x.run)
    api?.ClearCookies(x.id)
  } // Liberamos recursos temporales.
  async function review(items = tabs) {
    // Revisamos cambios antes de descartar.
    for (const x of items) {
      if (x.busy && !confirm(tr('cancel_active_request'))) return false
      if (dirty(x)) {
        if (confirm(label(x) + tr('save_changes'))) {
          if (!(await save(x))) return false
        } else if (!confirm(tr('discard_changes'))) return false
      }
    }
    if (items === tabs && envDirty && !confirm(tr('discard_environment_changes'))) return false
    return true
  }
  async function close(x: Tab) {
    // Cerramos sin perder cambios accidentalmente.
    if (!(await review([x]))) return
    release(x)
    if (x.file) closed.push({ ...fresh(), file: x.file })
    tabs = tabs.filter((a) => a.id !== x.id)
    if (!tabs.length) tabs = [fresh()]
    if (selected === x.id) selected = tabs[0].id
  }
  async function activity() {
    if (!api) return // Solo consultamos el motor nativo.
    const currentFilter = filter // Identificamos la búsqueda vigente.
    const results = await api.History(currentFilter, limit) // Esperamos a SQLite.
    if (currentFilter === filter) history = results // Ignoramos respuestas antiguas.
  } // Leemos la página actual.
  async function manage(path: string, action: string) {
    // Administramos elementos del explorador.
    const dest = action === 'delete' ? '' : prompt(tr('path_inside_workspace'), path || 'requests')
    if (dest === null || !api) return
    if (action === 'delete' && !confirm(tr('delete') + path + '?')) return
    if (action === 'mkdir') {
      await api.Manage(action, dest, '')
      await refresh()
      return
    } // La carpeta nueva usa el nombre indicado.
    if (
      (path === env || env.startsWith(path + '/')) &&
      envDirty &&
      !confirm(tr('discard_environment_changes'))
    )
      return // Revisamos variables antes de moverlas.
    const affected = tabs.filter((x) => x.file === path || x.file.startsWith(path + '/')) // Protegemos documentos abiertos.
    if (path && affected.length && !(await review(affected))) return
    await api.Manage(action, path, dest) // Actualizamos el sistema de archivos.
    for (const x of affected) {
      x.file = action === 'delete' ? '' : dest + x.file.slice(path.length)
      if (!x.file) {
        x.saved = ''
        x.revision = ''
      }
    } // Conservamos referencias.
    if (env === path || env.startsWith(path + '/')) {
      if (action === 'delete') resetEnv()
      else env = dest + env.slice(path.length)
    }
    await refresh()
  }
  function validJSON(text: string) {
    try {
      JSON.parse(text)
      return true
    } catch {
      return false
    }
  } // Comprobamos la sintaxis.
  function indent(text: string) {
    return applyEdits(
      text,
      indentJSON(text, undefined, { tabSize: prefs.indent, insertSpaces: true }),
    )
  } // Ajustamos solo los espacios.
  function jsonProblem(text: string) {
    // Mostramos línea y columna de sintaxis.
    const problems: ParseError[] = [] // Registramos posiciones del analizador.
    parse(text, problems, { disallowComments: true }) // Detectamos errores incluso en WebKit.
    const lines = text.slice(0, problems[0]?.offset || 0).split('\n') // Contamos las líneas previas.
    return (
      tr('invalid_json_check_body_or_use_text') +
      ' (' +
      lines.length +
      ', ' +
      (lines.at(-1)!.length + 1) +
      ')'
    ) // Señalamos la posición.
  }
  function format() {
    try {
      JSON.parse(t.body)
      t.body = indent(t.body)
    } catch (e) {
      toast(e)
    }
  } // Aplicamos sangría.
  async function send(x: Tab) {
    // Ejecutamos independientemente de la pestaña activa.
    if (x.busy) {
      api?.Cancel(x.run)
      return
    }
    if (!api) return toast(tr('run_moquis_desktop'))
    if (!x.url) {
      urlField.focus()
      return
    }
    if (x.mode === 'JSON' && x.body && !x.body.includes('{{') && !validJSON(x.body)) {
      x.error = jsonProblem(x.body)
      return
    }
    if (x.headers.some((r) => r.on && r.key && !/^[A-Za-z0-9!#$%&'*+.^_|~-]+$/.test(r.key))) {
      x.error = tr('invalidHeader')
      return
    } // Validamos nombres.
    if (x.run) api.Release(x.run) // Liberamos respuestas anteriores.
    const id = crypto.randomUUID()
    x.run = id
    x.busy = true
    x.error = ''
    x.res = null
    x.view = 0 // Iniciamos un envío nuevo.
    try {
      const result = await api.Send(input(x, values))
      if (x.run === id && tabs.includes(x)) x.res = result
      else api.Release(id)
      if (result.warning) toast(tr('history_unavailable'))
    } catch (err) {
      x.error = msg(err)
    } finally {
      x.busy = false
      if (side === 1) await activity()
    }
  }
  async function runBatch() {
    // Ejecutamos en orden las plantillas seleccionadas.
    if (running || !batch.length || !confirm(tr('run_selected_requests_they_may_modify_data')))
      return
    for (const path of batch) {
      // Revisamos las referencias antes de lanzar el lote.
      const pending = tabs.find((x) => x.file === path)
      if (pending?.busy || (pending && dirty(pending))) return toast(tr('pending'))
      const [raw] = await api!.Read(path) // Consultamos el archivo que se ejecutará.
      const item = JSON.parse(raw)
      if (!methods.includes(item.method) || typeof item.url !== 'string') return toast('JSON')
      for (const match of raw.matchAll(/\{\{(\w+)\}\}/g))
        if (!Object.hasOwn(values, match[1])) return toast(match[0])
    }
    running = true
    summary = []
    dismiss()
    let count = 0
    try {
      for (const path of [...batch].sort()) {
        if (!running) break
        const item = await openFile(path)
        if (!item || item.busy || !running) break
        batchTab = item.id
        await send(item)
        summary.push(path + ' · ' + (item.res?.status || item.error))
        progress = String(++count) + ' / ' + batch.length
        if (item.error) break
      }
    } finally {
      running = false
      show('summary')
    }
  }
  function selectSide(i: number) {
    hidden = false
    side = i
    filter = ''
    limit = 50
    if (i === 1) void activity()
  } // Cambiamos de sección.
  function move(e: PointerEvent) {
    // Ajustamos dimensiones mientras se arrastra.
    if (resizing === 'side') prefs.side = Math.max(200, Math.min(420, e.clientX - 48))
    if (resizing === 'panels') {
      const r = panels.getBoundingClientRect()
      prefs.ratio = Math.max(
        25,
        Math.min(
          75,
          100 * (stacked ? (e.clientY - r.top) / r.height : (e.clientX - r.left) / r.width),
        ),
      )
    }
  }
  async function keys(e: KeyboardEvent) {
    // Atajos compartidos.
    if (modal?.open) {
      if (dialog === 'commands' && ['ArrowDown', 'ArrowUp', 'Enter'].includes(e.key)) {
        e.preventDefault()
        const buttons = [...modal.querySelectorAll<HTMLButtonElement>('.form button')]
        const current = buttons.findIndex((b) => b === document.activeElement)
        if (e.key === 'Enter') buttons[Math.max(0, current)]?.click()
        else
          buttons[
            (current + (e.key === 'ArrowDown' ? 1 : -1) + buttons.length) % buttons.length
          ]?.focus()
      }
      return
    }
    if (e.defaultPrevented) return // Respetamos menús y búsquedas de CodeMirror.
    if (e.key === 'Escape' && t.busy) api?.Cancel(t.run)
    if (e.altKey && e.shiftKey && e.key.toLowerCase() === 'f') format()
    if (!e.ctrlKey) return
    const key = e.key.toLowerCase()
    if (
      !['enter', 't', 'w', 's', 'o', 'l', 'b', 'k', ',', 'tab'].includes(key) &&
      !(e.shiftKey && key === 'f')
    )
      return
    e.preventDefault()
    if (key === 'enter') await send(t)
    if (key === 't') {
      const last = e.shiftKey ? closed.pop() : null
      if (last) await openFile(last.file)
      else add()
    }
    if (key === 'w') await close(t)
    if (key === 's') await save(t, e.shiftKey)
    if (key === 'o') {
      if (e.shiftKey || !workspace) await folder()
      selectSide(0)
      await tick()
      searchField?.focus()
    }
    if (key === 'b') hidden = !hidden
    if (key === 'l') {
      urlField.focus()
      urlField.select()
    }
    if (key === 'f') {
      selectSide(0)
      await tick()
      searchField?.focus()
    }
    if (key === 'k') show('commands')
    if (key === ',') show('settings')
    if (key === 'tab')
      selected = tabs[(tabs.indexOf(t) + (e.shiftKey ? -1 : 1) + tabs.length) % tabs.length].id
  }
  onMount(() => {
    // Conectamos los eventos nativos.
    const failure = (e: PromiseRejectionEvent) => {
      e.preventDefault()
      toast(e.reason)
    } // Mostramos errores asíncronos.
    window.addEventListener('unhandledrejection', failure)
    window.runtime?.EventsOn('close-request', async () => {
      if (await review()) {
        persist()
        try {
          await api?.SaveSettings?.(localStorage.getItem('moquis-session') || '{}')
        } catch (err) {
          toast(err)
          if (!confirm(tr('exit_without_saving_preferences'))) return
        }
        api?.Quit()
      }
    }) // Confirmamos el cierre.
    async function init() {
      if (!api) return
      version = await api.Ready()
      if (api.Settings) {
        Object.assign(restored, JSON.parse(await api.Settings()))
        prefs = { ...defaults, ...restored.prefs }
      } // Restauramos preferencias locales.
      workspace = await api.Workspace(false)
      if (workspace) {
        await refresh()
        if (restored.workspace === workspace && prefs.restore) {
          for (const path of restored.files || []) if (files.includes(path)) await openFile(path)
          if (restored.env && files.includes(restored.env)) await loadEnv(restored.env)
          selected = tabs.find((x) => x.file === restored.active)?.id || selected
        }
      }
    }
    init().finally(() => (ready = true))
    return () => window.removeEventListener('unhandledrejection', failure)
  })
  $effect(() => {
    if (ready) persist()
  }) // Conservamos solo referencias y ajustes.
  let reveal = $state(false),
    palette = $state('') // Preferencias temporales.
  $effect(() => {
    document.documentElement.lang = prefs.lang
  }) // Indicamos el idioma al lector de pantalla.
  $effect(() => {
    void t.id
    reveal = false
  }) // Protegemos datos al cambiar de pestaña.
  let actions = $derived([
    { label: tr('send'), run: () => send(t) },
    { label: tr('history'), run: () => selectSide(1) },
    { label: tr('environments'), run: () => selectSide(2) },
    { label: tr('layout'), run: () => (prefs.stack = !prefs.stack) },
    {
      label: tr('close_saved_tabs'),
      run: async () => {
        for (const x of [...tabs]) if (x.file && !dirty(x) && !x.busy) await close(x)
      },
    },
    { label: tr('close_tab'), run: () => close(t) },
    { label: tr('new_request'), run: add },
    { label: tr('open_folder'), run: folder },
    { label: tr('save_as'), run: () => save(t, true) },
    { label: tr('duplicate_tab'), run: () => duplicate(t) },
    { label: tr('rename'), run: () => (t.name = prompt(tr('name'), label(t)) || t.name) },
    {
      label: tr('close_other_tabs'),
      run: async () => {
        for (const x of [...tabs]) if (x !== t) await close(x)
      },
    },
    { label: tr('settings'), run: () => show('settings') },
  ]) // Acciones del menú.
</script>

<svelte:window
  bind:innerWidth={width}
  onkeydown={keys}
  onpointermove={move}
  onpointerup={() => (resizing = '')}
  onfocus={async () => {
    if (ready && workspace) {
      await refresh()
      for (const x of tabs)
        if (x.file)
          x.external = !files.includes(x.file) || (await api!.Read(x.file))[1] !== x.revision
    }
  }}
/>
{#snippet pairs(list: Row[], name: string, masked = false)}
  <div class="pairs">
    {#if list.some((r, i) => r.on && r.key && list
          .slice(i + 1)
          .some((next) => next.on && next.key === r.key))}<p>{tr('lastWins')}</p>{/if}
    <div class="row muted"><span>✓</span><span>{tr('key')}</span><span>{tr('value')}</span></div>
    {#each list as r, i}
      <div class="row">
        <input aria-label="Enabled" type="checkbox" bind:checked={r.on} /><input
          list={list === t.headers ? 'headers' : undefined}
          aria-label="Key"
          placeholder={tr('key')}
          bind:value={r.key}
        /><input
          list="env-keys"
          aria-label="Value"
          type={(masked || sensitive(r.key)) && !reveal ? 'password' : 'text'}
          placeholder={tr('value')}
          onkeydown={(e) => {
            if (e.key === 'Enter' && !e.ctrlKey) {
              const field = e.currentTarget
              list.splice(i + 1, 0, { key: '', value: '', on: true })
              tick().then(() =>
                field.parentElement?.nextElementSibling
                  ?.querySelector<HTMLInputElement>('input[aria-label=Key]')
                  ?.focus(),
              )
            }
          }}
          bind:value={r.value}
        /><button title={tr('deleteAlt')} onclick={() => list.splice(i, 1)}><X /></button>
      </div>
    {/each}
    <button
      class="accent"
      onclick={async () => {
        list.push({ key: '', value: '', on: true })
        await tick()
      }}
    >
      <Plus />{name}
    </button>
  </div>
{/snippet}
{#snippet limits(x: Tab | Prefs)}
  <label>Timeout (s)<input type="number" min="1" max="86400" bind:value={x.timeout} /></label>
  <label>{tr('limit')} (MiB)<input type="number" min="1" max="256" bind:value={x.max} /></label>
  <label>{tr('redirectsAlt')}<input type="number" min="1" max="100" bind:value={x.hops} /></label>
  <label><input type="checkbox" bind:checked={x.stop} />{tr('stop_redirects')}</label>
  <label><input type="checkbox" bind:checked={x.cookies} />{tr('keep_cookies')}</label>
  <label><input type="checkbox" bind:checked={x.private} />{tr('skip_history')}</label>
{/snippet}
<div
  class="app"
  data-theme={prefs.theme}
  style:--code={prefs.font + 'px'}
  style:font-size={(14 * prefs.scale) / 100 + 'px'}
>
  <header>
    <svg width="28" height="28" viewBox="0 0 32 32" aria-label="Moquis">
      <path
        d="M3 25V7l13 13L29 7v18M10 25v-5m12 5v-5"
        stroke="var(--accent)"
        fill="none"
        stroke-width="4"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
    <strong class="brand">Moquis</strong>
    <button title="Ctrl+B" onclick={() => (hidden = !hidden)}><PanelLeft /></button>
    <button onclick={() => show('commands')}><Menu />{tr('file')}</button>
    <button onclick={() => show('commands')}><Search />{tr('commands')} <kbd>Ctrl K</kbd></button>
    <div class="grow"></div>
    <Globe /><select
      aria-label="Environment"
      value={env}
      onchange={(e) => loadEnv(e.currentTarget.value)}
    >
      <option value="">
        {tr('no_environment')}
      </option>{#each files.filter((p) => ((p.startsWith('env/') || metadata[p]?.method === 'ENV') && p.endsWith('.json')) || p === env) as p}<option
          value={p}
        >
          {p.split('/').pop()}
        </option>{/each}
    </select>
    <button title={tr('layout')} onclick={() => (prefs.stack = !prefs.stack)}>
      {#if stacked}<Columns2 />{:else}<Rows2 />{/if}
    </button>
    <button title={tr('settingsAlt')} onclick={() => show('settings')}><Settings /></button>
  </header>
  <div class="layout">
    <nav>
      {#each [FolderOpen, History, SlidersHorizontal] as Icon, i}
        <button
          class:chosen={!hidden && side === i}
          title={nav[i]}
          onclick={() => (!hidden && side === i ? (hidden = true) : selectSide(i))}
        >
          <Icon size={20} />
        </button>
      {/each}
      <div class="grow"></div>
      <button title="Ctrl+," onclick={() => show('settings')}><Settings size={19} /></button>
    </nav>
    {#if !hidden}
      <aside style:width={prefs.side + 'px'}>
        <div class="bar">
          <b>{nav[side]}</b>
          <div class="grow"></div>
          {#if side === 0}<button title={tr('open_folder')} onclick={folder}>
              <FolderOpen />
            </button><button
              title={tr('new_folder')}
              disabled={!workspace}
              onclick={() => manage('', 'mkdir')}
            >
              <FolderPlus />
            </button><button title="Ctrl+T" onclick={add}><Plus /></button>
          {:else if side === 1}<button title={tr('refresh')} onclick={activity}>
              <RotateCw />
            </button><button
              title={tr('clear')}
              onclick={async () => {
                if (confirm(tr('clear_all_history'))) {
                  await api?.DeleteHistory(0)
                  await activity()
                }
              }}
            >
              <Trash2 />
            </button>
          {:else}<button onclick={() => show('env')}><SlidersHorizontal />{tr('edit')}</button>{/if}
        </div>
        <div class="search">
          <Search /><input
            bind:this={searchField}
            placeholder={tr('search')}
            bind:value={filter}
            oninput={() => {
              if (side === 1) tick().then(activity)
            }}
          />
        </div>
        <div class="scroll">
          {#if side === 1}
            {#each history as h}
              <div class="line">
                <button
                  class="entry"
                  onclick={() => {
                    add()
                    tabs.at(-1)!.method = h.method
                    tabs.at(-1)!.url = h.url
                  }}
                >
                  <span>
                    <b class={h.method}>{h.method}</b>
                    {h.status || 'ERROR'} · {h.ms} ms · {h.size} B
                  </span><span>{h.url}</span><small title={h.date}>
                    {new Date(h.date.replace(' ', 'T')).toLocaleString(prefs.lang)}
                  </small>
                </button><button
                  title={tr('deleteAlt')}
                  onclick={async () => {
                    if (confirm(tr('delete_entry'))) {
                      await api?.DeleteHistory(h.id)
                      await activity()
                    }
                  }}
                >
                  <X />
                </button>
              </div>
            {:else}<p>{tr('no_activity')}</p>{/each}
            {#if history.length === limit}<button
                onclick={() => {
                  limit += 50
                  activity()
                }}
              >
                {tr('more')}
              </button>{/if}
          {:else if !workspace}
            <div class="starter">
              <FolderOpen size={26} /><b>{tr('your_workspace')}</b>
              <p>{tr('open_a_folder_to_organize_your_requests')}</p>
              <button class="outline" onclick={folder}>{tr('open_folder')}</button>
            </div>
          {:else}
            <div class="bar">
              <b class="truncate">{workspace.split('/').pop()}</b>
              <div class="grow"></div>
              {#if side === 0}<button
                  title={tr('run_collection')}
                  onclick={() => {
                    batch = []
                    show('batch')
                  }}
                >
                  <Play />
                </button>{/if}
            </div>
            {#each files.filter((p) => (p + ' ' + (metadata[p]?.method || '') + ' ' + (metadata[p]?.url || ''))
                  .toLowerCase()
                  .includes(filter.toLowerCase()) && (side === 2 ? p.endsWith('.json') && !methods.includes(metadata[p]?.method) : !p.startsWith('env/') && metadata[p]?.method !== 'ENV') && (filter || side === 2 || !fold.some((f) => p !== f && p.startsWith(f)))) as path}
              {@const dir = path.endsWith('/')}
              <div
                class="line"
                class:chosen={t.file === path}
                style:padding-left={Math.min(
                  48,
                  (path.replace(/\/$/, '').split('/').length - 1) * 12,
                ) + 'px'}
              >
                <button
                  class="grow"
                  title={path}
                  onclick={() =>
                    dir
                      ? (fold = fold.includes(path)
                          ? fold.filter((f) => f !== path)
                          : [...fold, path])
                      : side === 2
                        ? loadEnv(path)
                        : openFile(path)}
                >
                  {#if dir}<FolderOpen />{:else if metadata[path]?.method}<b
                      class={metadata[path].method}
                    >
                      {metadata[path].method}
                    </b>{:else}<Braces />{/if}<span class="truncate">
                    {side === 2 ? path : path.replace(/\/$/, '').split('/').pop()}
                  </span>
                </button>
                <button title={tr('move')} onclick={() => manage(path.replace(/\/$/, ''), 'move')}>
                  <Ellipsis />
                </button><button
                  title={tr('deleteAlt')}
                  onclick={() => manage(path.replace(/\/$/, ''), 'delete')}
                >
                  <Trash2 />
                </button>
              </div>
            {/each}
            {#if side === 0}<button class="accent" onclick={add}>
                <FilePlus />{tr('new_request')}
              </button>{:else}<button
                onclick={() => {
                  if (!envDirty || confirm(tr('discard'))) {
                    resetEnv()
                    show('env')
                  }
                }}
              >
                <Plus />{tr('new_environment')}
              </button>{/if}
          {/if}
        </div>
      </aside>
      <button
        class="split"
        aria-label="Sidebar"
        onkeydown={(e) =>
          (prefs.side = Math.min(
            420,
            Math.max(
              200,
              prefs.side + (e.key === 'ArrowLeft' ? -10 : e.key === 'ArrowRight' ? 10 : 0),
            ),
          ))}
        onpointerdown={() => (resizing = 'side')}
        ondblclick={() => (prefs.side = 252)}
        onclick={() => {}}
      ></button>
    {/if}
    <main>
      <div class="tabs">
        {#each tabs as x (x.id)}
          <div
            class="tab"
            class:active={x === t}
            role="group"
            draggable="true"
            ondragstart={() => (drag = x.id)}
            ondragover={(e) => e.preventDefault()}
            ondrop={() => {
              const i = tabs.findIndex((v) => v.id === drag)
              const target = tabs.indexOf(x)
              if (i >= 0 && i !== target) {
                const moved = tabs.splice(i, 1)[0]
                tabs.splice(target, 0, moved)
              }
            }}
          >
            <button onclick={() => (selected = x.id)}>
              <b class={x.method}>{x.method}</b><span class="truncate">{label(x)}</span>{x.busy
                ? '◌'
                : x.error
                  ? '!'
                  : dirty(x)
                    ? '•'
                    : ''}
            </button>
            <button title="Ctrl+W" onclick={() => close(x)}><X size={13} /></button>
          </div>
        {/each}
        <button title="Ctrl+T" onclick={add}><Plus /></button>
      </div>
      {#if t.external}<div class="bar">
          {tr('external_changes')}<button
            onclick={() => {
              if (confirm(tr('reload_from_disk'))) openFile(t.file, true)
            }}
          >
            <RotateCw />
          </button><button onclick={() => save(t, true)}>{tr('save_copy')}</button>
        </div>{/if}
      <datalist id="env-keys">
        {#each Object.keys(values) as key}<option value={'{{' + key + '}}'}></option>{/each}
      </datalist>
      <datalist id="headers">
        {#each ['Accept', 'Authorization', 'Content-Type', 'User-Agent', 'Cache-Control', 'X-API-Key'] as key}<option
            value={key}
          ></option>{/each}
      </datalist>
      <div class="address">
        <div class="url">
          <select aria-label="Method" class={t.method} bind:value={t.method}>
            {#each methods as m}<option>{m}</option>{/each}
          </select>
          <input
            bind:this={urlField}
            aria-label="URL"
            placeholder="https://api.example.com/users"
            list="env-keys"
            bind:value={t.url}
            onkeydown={(e) => {
              if (e.key === 'Enter' && !e.ctrlKey) send(t)
            }}
          />
          <button
            title={tr('preview_url')}
            onclick={async () => {
              if (confirm(tr('may_contain_private_data_show')))
                prompt('URL', await api!.Preview(input(t, values)))
            }}
          >
            <Globe />
          </button>
        </div>
        <button class="primary" class:danger={t.busy} onclick={() => send(t)}>
          {#if t.busy}<Square />{tr('cancel')}{:else}<Send />{tr('send')}{/if}
        </button>
        <button title="Ctrl+S" disabled={!t.url} onclick={() => save(t)}><Save /></button>
      </div>
      <div class="panels" bind:this={panels} class:stacked style:--ratio={prefs.ratio + '%'}>
        <section>
          <div class="bar title">
            <b>{tr('request')}</b>{#if t.url.includes('{{')}<small class="accent">
                {t.url.match(/\{\{\w+\}\}/g)?.join(' ')}
              </small>{/if}
            <div class="grow"></div>
            <button title={tr('duplicate')} onclick={() => duplicate(t)}><Copy /></button>
          </div>
          <div class="strip">
            {#each sections as section, i}<button
                class:current={t.section === i}
                onclick={() => {
                  t.section = i
                  reveal = false
                }}
              >
                {section}{i === 0 && t.query.length
                  ? ' ' + t.query.length
                  : i === 1 && t.headers.length
                    ? ' ' + t.headers.length
                    : ''}
              </button>{/each}
          </div>
          {#key t.id}
            {#if t.section === 0 || t.section === 1}
              <div class="scroll">
                {@render pairs(
                  t.section === 0 ? t.query : t.headers,
                  t.section === 0 ? tr('add_parameter') : tr('add_header'),
                )}
                {#if t.url.includes('?') && t.section === 0}<p>URL · {t.url.split('?')[1]}</p>{/if}
                {#if t.section === 1}
                  {#if t.body && t.mode !== 'None'}<p>Content-Type · {t.mode}</p>{/if}
                  {#if t.auth !== 'None'}<p>Auth · {t.auth}</p>{/if}
                  <label>
                    <input type="checkbox" bind:checked={reveal} />{tr('show_values')}
                  </label>{/if}
              </div>
            {:else if t.section === 2}
              <div class="bar">
                <select aria-label="Body" bind:value={t.mode}>
                  {#each ['None', 'JSON', 'Text', 'XML', 'Form'] as m}<option>{m}</option>{/each}
                </select>
                {#if t.mode === 'JSON'}<button onclick={format}>
                    <Braces />{tr('format')}
                  </button>{/if}
                <button onclick={() => copy(t.body)} title={tr('copy')}><Copy /></button><button
                  onclick={() => (t.body = '')}
                  title={tr('clearAlt')}
                >
                  <Trash2 />
                </button>
              </div>
              {#if t.mode === 'Form'}<small>name=Ada&amp;id=42</small>{/if}
              {#if t.mode !== 'None'}{#key [t.mode, prefs.lines, prefs.wrap, prefs.indent].join()}<Editor
                    bind:value={t.body}
                    keys={Object.keys(values)}
                    {prefs}
                    mode={t.mode}
                  />{/key}{/if}
            {:else if t.section === 3}
              <div class="scroll form">
                <label>
                  <KeyRound />Auth<select bind:value={t.auth}>
                    {#each ['None', 'Bearer', 'Basic', 'Key', 'Query'] as m}<option value={m}>
                        {m === 'Key' ? 'API Key · Header' : m === 'Query' ? 'API Key · Query' : m}
                      </option>{/each}
                  </select>
                </label>
                {#if t.auth === 'Basic'}<label>
                    {tr('user')}<input bind:value={t.user} />
                  </label>{/if}
                {#if ['Key', 'Query'].includes(t.auth)}<label>
                    Key<input bind:value={t.key} />
                  </label>{/if}
                {#if t.auth !== 'None'}<label>
                    {t.auth === 'Basic' ? tr('password') : 'Token'}<input
                      type={reveal ? 'text' : 'password'}
                      bind:value={t.secret}
                    />
                  </label>
                  <label><input type="checkbox" bind:checked={reveal} />{tr('reveal')}</label>
                  <p>{tr('session_only_auth_overrides_manual_authorization')}</p>{/if}
              </div>
            {:else}
              <div class="scroll form">
                {@render limits(t)}<button
                  onclick={() =>
                    Object.assign(t, {
                      timeout: prefs.timeout,
                      hops: prefs.hops,
                      max: prefs.max,
                      stop: prefs.stop,
                      cookies: prefs.cookies,
                      private: prefs.private,
                    })}
                >
                  {tr('reset_limits')}
                </button><label>
                  Cookie<input type="password" bind:value={t.cookie} placeholder="session=…" />
                </label><button
                  onclick={() => {
                    api?.ClearCookies(t.id)
                    t.cookie = ''
                    toast('OK')
                  }}
                >
                  {tr('clear_cookies')}
                </button>
              </div>
            {/if}
          {/key}
        </section>
        <button
          aria-label="Resize"
          class="split"
          onkeydown={(e) =>
            (prefs.ratio = Math.min(
              75,
              Math.max(25, prefs.ratio + (['ArrowLeft', 'ArrowUp'].includes(e.key) ? -5 : 5)),
            ))}
          onpointerdown={() => (resizing = 'panels')}
          ondblclick={() => (prefs.ratio = 50)}
          onclick={() => {}}
        ></button>
        {#key t.id}<ResponsePanel bind:t {prefs} {tr} {copy} {send} {indent} {validJSON} />{/key}
      </div>
    </main>
  </div>
  <footer>
    <span class="accent">◆</span>
    {version}
    <div class="grow"></div>
    {running ? progress : dirty(t) ? tr('unsaved_changes') : t.file || 'HTTP'}<span>
      UTF-8
    </span><span>{prefs.scale}%</span>
    {#if running}<button
        onclick={() => {
          running = false
          api?.Cancel(tabs.find((x) => x.id === batchTab)?.run || '')
        }}
      >
        {tr('stop_batch')}
      </button>{/if}
  </footer>
  {#if notice}<div class="toast" role="status">{notice}</div>{/if}
  <dialog
    bind:this={modal}
    onclose={() => {
      dialog = ''
      palette = ''
    }}
  >
    <div class="bar title">
      <b>
        {dialog === 'summary'
          ? tr('results')
          : dialog === 'settings'
            ? tr('settingsAlt')
            : dialog === 'env'
              ? nav[2]
              : dialog === 'batch'
                ? tr('run_collection')
                : tr('commands')}
      </b>
      <div class="grow"></div>
      <button onclick={dismiss}><X /></button>
    </div>
    <div class="form">
      {#if dialog === 'settings'}
        <label>
          {tr('language')}<select bind:value={prefs.lang}>
            <option value="es">Español</option><option value="en">English</option>
          </select>
        </label>
        <label>
          {tr('theme')}<select bind:value={prefs.theme}>
            <option value="auto">Auto</option><option value="dark">{tr('dark')}</option><option
              value="light"
            >
              {tr('light')}
            </option>
          </select>
        </label>
        <label>
          {tr('scale')}<input
            type="range"
            min="85"
            max="125"
            bind:value={prefs.scale}
          />{prefs.scale}%
        </label>
        <label>
          {tr('font')}<input type="range" min="11" max="24" bind:value={prefs.font} />{prefs.font}px
        </label>
        <label>
          {tr('indent')}<input type="number" min="1" max="8" bind:value={prefs.indent} />
        </label>
        <label><input type="checkbox" bind:checked={prefs.lines} />{tr('line_numbers')}</label>
        <label><input type="checkbox" bind:checked={prefs.wrap} />{tr('wrap_lines')}</label>
        <label>
          <input type="checkbox" bind:checked={prefs.restore} />{tr('restore_saved_tabs')}
        </label>
        <hr />
        {@render limits(prefs)}
        <button onclick={() => (prefs = { ...defaults })}>{tr('restore_defaults')}</button>
        <button
          onclick={() => {
            secrets = []
            for (const x of tabs) {
              x.secret = ''
              x.user = ''
              x.cookie = ''
              api?.ClearCookies(x.id)
            }
          }}
        >
          {tr('clear_credentials_and_cookies')}
        </button>
        <p>{version} · Go · Svelte · Wails · CodeMirror · Lucide</p>
        <button onclick={() => copy('https://github.com/ksanxxbu/moquis')}>
          {tr('copy_repository_link')}
        </button>
        <p>{tr('current_folder')} · {workspace || '—'}</p>
      {:else if dialog === 'env'}
        <p>{env || tr('new_environment')}</p>
        {@render pairs(variables, tr('add_variable'))}
        <p>{tr('session_secrets_memory_only')}</p>
        {@render pairs(secrets, tr('add_secret'), true)}
        <button
          class="primary"
          onclick={async () => {
            if (await saveEnv()) dismiss()
          }}
        >
          {tr('save')}
        </button>
        <button onclick={() => saveEnv(true)}>{tr('save_copy')}</button>
      {:else if dialog === 'summary'}{#each summary as line}<p>
            {line}
          </p>{/each}{:else if dialog === 'batch'}
        {#each files.filter((f) => f.endsWith('.json') && !f.startsWith('env/') && metadata[f]?.method !== 'ENV') as path}<label>
            <input type="checkbox" bind:group={batch} value={path} />{path}
          </label>{/each}
        <button class="primary" onclick={runBatch} disabled={!batch.length}>
          {tr('run')} ({batch.length})
        </button>
      {:else}
        <input placeholder={tr('search_commands')} bind:value={palette} />
        {#each actions.filter((a) => a.label
            .toLowerCase()
            .includes(palette.toLowerCase())) as action}<button
            onclick={() => {
              dismiss()
              action.run()
            }}
          >
            {action.label}
          </button>{/each}
      {/if}
    </div>
  </dialog>
</div>
