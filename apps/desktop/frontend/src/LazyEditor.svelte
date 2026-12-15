<script lang="ts">
  import type { Settings } from './model' // Compartimos las opciones de CodeMirror.
  let {
    value = $bindable(),
    keys = [],
    prefs,
    mode = '',
    readonly = false,
  }: {
    value: string
    keys?: string[]
    prefs: Settings
    mode?: string
    readonly?: boolean
  } = $props() // Conservamos la edición bidireccional.
  const editorModule = import('./Editor.svelte') // Cargamos CodeMirror cuando hay un documento.
</script>

{#await editorModule}
  <div class="empty" aria-busy="true">…</div>
{:then editor}
  <editor.default bind:value {keys} {prefs} {mode} {readonly} />
{:catch error}
  <div role="alert">{String(error)}</div>
{/await}
