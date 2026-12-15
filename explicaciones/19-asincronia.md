# 19 · Promesas, async y await

La red tarda un tiempo que desconocemos. Una promesa representa un resultado futuro. Una función marcada con `async` puede usar `await` para esperar ese resultado mientras la ventana sigue respondiendo a tus acciones.

## Sigue el código en [App.svelte](../apps/desktop/frontend/src/App.svelte)

Busca la llamada a `Send`. Sigue el camino en el que llega una respuesta y el camino en el que falla la llamada. `try` reúne la operación, `catch` recibe el error y `finally` permite terminar la limpieza en ambos casos.

## Pruébalo

Con la API de ejemplo encendida, envía un GET a `http://127.0.0.1:18323/slow`. Abre otra pestaña mientras esperas. Regresa después de diez segundos. Comprueba qué pestaña recibió el resultado.

[Índice](README.md) · [Siguiente capítulo](20-cancelacion.md)
