# 17 · Cómo se monta el editor de código

CodeMirror mantiene el texto, la selección y la posición del cursor. [LazyEditor](../apps/desktop/frontend/src/LazyEditor.svelte) carga el componente cuando se necesita. Así la primera pantalla puede mostrarse sin preparar todo el editor.

## Sigue el código en [Editor.svelte](../apps/desktop/frontend/src/Editor.svelte)

Al montarse el componente, `onMount` crea un `EditorView`. El campo parent indica dónde dibujarlo y doc contiene el texto inicial. Las extensiones añaden búsqueda, autocompletado y colores. Al desmontarlo se debe liberar la vista para evitar editores duplicados.

## Pruébalo

Abre el cuerpo de una copia de create.json con el entorno local seleccionado. Escribe dos llaves de apertura para ver sugerencias de variables. Pulsa Ctrl+F dentro del editor para buscar texto.

[Índice](README.md) · [Siguiente capítulo](18-respuestas.md)
