<script lang="ts">
  import { Copy, Download, RotateCw, ArrowDownLeft } from '@lucide/svelte' // Acciones del resultado.
  import Tree from './Tree.svelte' // Exploramos objetos JSON.
  import Editor from './LazyEditor.svelte' // Mostramos código de solo lectura.
  import { api, type Tab, type Settings } from './model' // Accedemos a bytes originales en Go.
  import type { es } from './i18n/es' // Tipamos las traducciones.
  let {
    t = $bindable(),
    prefs,
    tr,
    copy,
    send,
    indent,
    validJSON,
  }: {
    t: Tab
    prefs: Settings
    tr: (key: keyof typeof es) => string
    copy: (text: string) => Promise<void>
    send: (item: Tab) => Promise<void>
    indent: (text: string) => string
    validJSON: (text: string) => boolean
  } = $props() // Operamos sobre la pestaña activa.
  let views = $derived([tr('body'), tr('headers'), 'Cookies', tr('redirects'), tr('details')]) // Pestañas de respuesta.
  let responseText = $derived(t.res?.body || '') // Leemos el texto seleccionado.
  let pretty = $derived.by(() => {
    if (t.format === 'Pretty' && responseText.length < 1048576 && validJSON(responseText))
      return indent(responseText)
    return responseText
  }) // Formato de lectura.
  let headerFilter = $state('') // Filtro del resultado.
</script>

<section>
  <div class="bar title">
    <b>{tr('response')}</b>
    <div class="grow"></div>
    {#if t.res}<b
        class:bad={t.res.code >= 400}
        class:POST={t.res.code >= 300 && t.res.code < 400}
        class="accent"
      >
        {t.res.status}
      </b><small>
        {t.res.ms} ms · {t.res.size} B
      </small>{/if}
  </div>
  {#if t.busy}<div class="empty"><RotateCw class="spin" />{tr('sending')}</div>
  {:else if t.error}<div class="empty bad">
      {t.error}<button onclick={() => send(t)}>{tr('retry')}</button>
    </div>
  {:else if t.res}
    {@const res = t.res}
    <div class="strip">
      {#each views as view, i}<button class:current={t.view === i} onclick={() => (t.view = i)}>
          {view}
        </button>{/each}
    </div>
    {#if !t.view}
      <div class="bar">
        <select aria-label="Format" bind:value={t.format}>
          <option>Pretty</option><option>Raw</option><option>Tree</option>
        </select>
        <div class="grow"></div>
        {#if res.partial && res.kind === 'text'}<button
            onclick={async () => {
              res.body = await api!.Body(t.run)
              res.partial = false
            }}
          >
            {tr('load_all')}
          </button>{/if}
        <button title={tr('copy')} onclick={() => copy(pretty)}><Copy /></button><button
          title={tr('download')}
          onclick={() => api?.Download(t.run)}
        >
          <Download />
        </button>
      </div>
      {#if res.partial}<small>{tr('previewOnly')}</small>{/if}
      {#if !res.size}<div class="empty">{tr('no_content')}</div>
      {:else if res.kind === 'image' && res.body}<img src={res.body} alt="Preview" />
      {:else if res.kind !== 'text'}<div class="empty">{res.type} · {res.size} B</div>
      {:else if t.format === 'Tree' && !res.partial && validJSON(responseText)}<div class="scroll">
          <button
            onclick={(e) =>
              e.currentTarget.parentElement
                ?.querySelectorAll('details')
                .forEach((d) => (d.open = true))}
          >
            {tr('expand')}
          </button>
          <button
            onclick={(e) =>
              e.currentTarget.parentElement
                ?.querySelectorAll('details')
                .forEach((d) => (d.open = false))}
          >
            {tr('collapse')}
          </button>
          <Tree data={JSON.parse(responseText)} />
        </div>
      {:else}{#key [t.run, t.format, prefs.lines, prefs.wrap, prefs.indent].join()}<Editor
            value={pretty}
            {prefs}
            readonly
            mode={res.type.includes('xml') ? 'XML' : 'JSON'}
          />{/key}{/if}
    {:else}<div class="scroll meta">
        {#if t.view === 1 || t.view === 2}
          <input placeholder={tr('search')} bind:value={headerFilter} />
          <small>{Object.keys(res.headers).length} {tr('headers')}</small>
          {#each Object.entries(res.headers).filter(([k]) => (t.view === 1 || k.toLowerCase() === 'set-cookie') && k
                .toLowerCase()
                .includes(headerFilter.toLowerCase())) as [k, lines]}
            {#each lines as line}<details>
                <summary>{k}</summary><button title={tr('copy')} onclick={() => copy(k)}>
                  {k}
                </button><code>{line}</code><button title={tr('copy')} onclick={() => copy(line)}>
                  <Copy />
                </button>
              </details>{/each}
          {:else}<p>—</p>{/each}
        {:else if t.view === 3}{#each res.redirects || [] as hop}<p>
              {hop.StatusCode} · {hop.From} → {hop.To}
            </p>{:else}<p>—</p>{/each}
        {:else}<p>{res.protocol} · {res.status}</p>
          <p>{res.type}</p>
          <p>{res.size} B · {res.ms} ms</p>{/if}
      </div>{/if}
  {:else}
    <div class="empty">
      <div class="emblem"><ArrowDownLeft size={28} /></div>
      <strong>{tr('waiting_for_a_request')}</strong><span>
        <kbd>Ctrl</kbd> + <kbd>Enter</kbd>
        {tr('to_send')}
      </span>
    </div>
  {/if}
</section>
