# 15 · Qué se actualiza al cambiar de pestaña

Svelte necesita saber qué datos pueden cambiar. `$state` marca el estado que la pantalla debe observar. En Moquis, `tabs` guarda la lista de pestañas y `selected` guarda el identificador elegido.

## Sigue el código en [App.svelte](../apps/desktop/frontend/src/App.svelte)

Lee la declaración de `t` de dentro hacia fuera. `find` busca la pestaña que coincide con selected. Si no la encuentra, `?? tabs[0]` usa la primera. `$derived` vuelve a calcular el resultado cuando cambian sus datos. Un `$effect` permite hacer algo externo, como actualizar el almacenamiento local.

## Pruébalo

Crea dos pestañas y escribe una URL distinta en cada una. Alterna entre ambas. Explica por qué basta con cambiar selected para mostrar la otra dirección sin copiarla en un segundo campo.

[Índice](README.md) · [Siguiente capítulo](16-editor-peticiones.md)
