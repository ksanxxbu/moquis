# 27 · Usar Moquis con el teclado

El foco señala qué control recibirá la siguiente tecla. Es importante distinguirlo de la pestaña activa. Puedes tener una pestaña abierta y el foco en el campo URL, en un botón o en el separador de paneles.

## Sigue el código en [App.svelte](../apps/desktop/frontend/src/App.svelte)

Busca `aria-label`, los manejadores de teclado y las reglas de foco en [style.css](../apps/desktop/frontend/src/style.css). Un botón con solo un icono necesita un nombre comprensible. Un contorno visible ayuda a encontrarlo sin depender del ratón.

## Pruébalo

Pulsa Ctrl+L, escribe la URL de la demo y envía con Ctrl+Enter. Usa Tab para llegar al separador y redimensiona con las flechas. Repite en los dos temas. Anota cualquier salto de foco o control difícil de distinguir. Esta práctica no sustituye una auditoría con lector de pantalla.

[Índice](README.md) · [Siguiente capítulo](28-testing-frontend.md)
