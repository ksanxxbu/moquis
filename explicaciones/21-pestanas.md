# 21 · Cómo se mantiene cada sesión por separado

Dos pestañas pueden pedir la misma URL y tener respuestas distintas. Por eso la dirección no sirve para identificarlas. Cada pestaña tiene un id estable y cada envío tiene otro identificador llamado run.

## Sigue el código en [App.svelte](../apps/desktop/frontend/src/App.svelte)

Busca `fresh()`. Primero crea una pestaña con `blank(prefs)`. Luego guarda una representación inicial con `serialize(tab)` para comparar cambios. Esa comparación en memoria permite saber si cerrar la pestaña podría hacerte perder trabajo. Guardar un archivo es una operación distinta.

## Pruébalo

Abre una pestaña con Ctrl+T, escribe una dirección y pulsa Ctrl+W. Cancela el cierre. Verifica que conservas el texto. Luego abre un archivo guardado, ciérralo sin cambios y usa Ctrl+Shift+T para recuperarlo.

[Índice](README.md) · [Siguiente capítulo](22-colecciones-desktop.md)
