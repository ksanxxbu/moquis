# 12 · Colores y temas con CSS

Una variable CSS da un nombre a un valor que se repite. En Moquis, `--accent` representa el turquesa de las acciones. Cuando una regla usa `var(--accent)`, el navegador elige el valor que corresponde al tema actual.

## Sigue el código en [style.css](../apps/desktop/frontend/src/style.css)

Busca `#2dd4bf` y `#0f766e`. El primero se distingue sobre superficies oscuras. El segundo es más oscuro para que se vea mejor sobre fondos claros. El modo automático consulta la preferencia del sistema mediante `prefers-color-scheme`.

## Pruébalo

Cambia entre claro y oscuro. Observa el botón Enviar y el contorno que aparece al navegar con Tab. Busca sus reglas en el archivo y comprueba qué valores comparten.

[Índice](README.md) · [Siguiente capítulo](13-layout.md)
