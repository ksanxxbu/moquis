# 10 · Tipos, interfaces y objetos

Una fila de parámetros puede tener la clave lang, el valor es y una casilla activada. Esa fila concreta es un objeto. El tipo `Row` describe qué debe tener cualquier fila. `key` y `value` son texto. `on` es un booleano, que solo admite verdadero o falso.

## Sigue el código en [model.ts](../apps/desktop/frontend/src/model.ts)

Un tipo o una interfaz pueden describir la forma de un objeto sin construirlo. La función `blank(p)` sí construye datos. Cada llamada crea otra petición con su propio identificador. `Settings = typeof defaults` obtiene la forma de las preferencias a partir del objeto inicial.

## Pruébalo

Busca `code` y `status` en `Result`. Para una respuesta correcta, uno puede contener 200 y el otro «200 OK». Decide cuál usarías para comprobar si el código está entre 200 y 299. La comparación numérica corresponde a `code`.

[Índice](README.md) · [Siguiente capítulo](11-comunicacion-go-svelte.md)
