# 14 · Props, eventos y reutilización

Las props son datos que recibe un componente. En el editor, `mode` indica cómo interpretar el texto y `readonly` indica si se permite editar. Así podemos usar el mismo editor para escribir una petición y para leer una respuesta.

## Sigue el código en [Editor.svelte](../apps/desktop/frontend/src/Editor.svelte)

Busca `$props()`. Ahí aparecen las entradas. `readonly = false` da un valor por defecto. `value = $bindable()` permite que el componente padre se entere de cambios al enlazar el valor. Un evento como un clic, en cambio, avisa de una acción puntual.

## Pruébalo

Abre el cuerpo de una petición y escribe una letra. Después intenta editar la respuesta. Busca en [el visor](../apps/desktop/frontend/src/ResponsePanel.svelte) cómo se activa el modo de lectura.

[Índice](README.md) · [Siguiente capítulo](15-reactividad.md)
