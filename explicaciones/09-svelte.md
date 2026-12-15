# 09 · Cómo leer un componente de Svelte

Un componente es una pieza de pantalla con datos y reglas. En un archivo Svelte, la parte entre `<script>` y `</script>` prepara esos datos. El marcado indica qué aparece en pantalla. Las llaves insertan el resultado de una expresión.

## Sigue el código en [App.svelte](../apps/desktop/frontend/src/App.svelte)

Busca `import ResponsePanel` y después `<ResponsePanel`. La primera aparición le dice a Svelte dónde está el archivo. La segunda coloca el visor en la pantalla y le entrega datos. Puedes leer [ese visor](../apps/desktop/frontend/src/ResponsePanel.svelte) por separado.

## Pruébalo

Busca un bloque `{#if` y su cierre `{/if}`. Escribe con tus palabras qué condición muestra esa parte de la pantalla. Cambia de pestaña en la aplicación y comprueba tu predicción.

[Índice](README.md) · [Siguiente capítulo](10-typescript.md)
