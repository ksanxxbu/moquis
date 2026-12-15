<script lang="ts">
  import { onMount } from 'svelte' // Montamos CodeMirror al abrir el editor.
  import { EditorView, lineNumbers } from '@codemirror/view' // Vista editable.
  import { EditorState } from '@codemirror/state' // Estado de texto.
  import { searchKeymap } from '@codemirror/search' // Buscamos y reemplazamos texto.
  import { autocompletion, closeBrackets } from '@codemirror/autocomplete' // Sugerimos variables.
  import { keymap } from '@codemirror/view' // Registramos atajos.
  import { minimalSetup } from 'codemirror' // Atajos y selección.
  import { json } from '@codemirror/lang-json' // Coloreamos JSON.
  import { xml } from '@codemirror/lang-xml' // Coloreamos XML.
  import type { Settings } from './model' // Preferencias visuales.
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
  } = $props() // Recibimos el texto.
  let host: HTMLDivElement // Contenedor de CodeMirror.
  let view = $state.raw<EditorView>() // Conservamos la instancia fuera del estado profundo.
  onMount(() => {
    // Abrimos el documento al mostrar la pestaña.
    view = new EditorView({
      parent: host,
      doc: value,
      extensions: [
        minimalSetup,
        keymap.of(searchKeymap),
        closeBrackets(),
        autocompletion({
          override: [
            (ctx) => {
              // Completamos referencias al entorno.
              const token = ctx.matchBefore(/\{\{\w*/) // Buscamos las llaves.
              return token
                ? { from: token.from, options: keys.map((key) => ({ label: '{{' + key + '}}' })) }
                : null // Proponemos claves existentes.
            },
          ],
        }),
        EditorState.readOnly.of(readonly),
        EditorState.tabSize.of(prefs.indent),
        prefs.lines ? lineNumbers() : [],
        prefs.wrap ? EditorView.lineWrapping : [],
        mode === 'JSON' ? json() : mode === 'XML' ? xml() : [],
        EditorView.updateListener.of((update) => {
          // Observamos las ediciones.
          if (update.docChanged && !readonly) value = update.state.doc.toString() // Actualizamos el borrador.
        }),
      ],
    }) // Creamos el editor.
    return () => view?.destroy() // Liberamos el DOM al salir.
  })
  $effect(() => {
    // Sincronizamos formateo y cambios externos.
    if (view && view.state.doc.toString() !== value)
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } }) // Reemplazamos el texto si cambió.
  })
</script>

<div class="editor" bind:this={host}></div>
