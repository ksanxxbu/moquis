# 18 · Cómo interpretar una respuesta

El código HTTP resume qué ocurrió. Un 404 indica que el servidor contestó y no encontró ese recurso. Un error de conexión significa que Moquis no consiguió una respuesta HTTP. Esa diferencia determina si hay un cuerpo y cabeceras para inspeccionar.

## Sigue el código en [ResponsePanel.svelte](../apps/desktop/frontend/src/ResponsePanel.svelte)

Go conserva los bytes originales y entrega una vista inicial de hasta 1 MiB. El visor permite leer texto o inspeccionar JSON en [Tree.svelte](../apps/desktop/frontend/src/Tree.svelte). Cada rama del árbol puede mostrar otras ramas. A esto se le llama recursión.

## Pruébalo

Envía profile.json y compara la vista de texto y el árbol. Después pide una ruta inexistente de la misma API. Comprueba que puedes ver un estado HTTP incluso cuando la operación solicitada falló.

[Índice](README.md) · [Siguiente capítulo](19-asincronia.md)
