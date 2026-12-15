# 26 · Una interfaz en dos idiomas

En vez de repetir la etiqueta de un botón por todo el proyecto, le damos una clave. Cada diccionario asocia esa clave con una frase. El idioma elegido determina qué diccionario se consulta.

## Sigue el código en [en.ts](../apps/desktop/frontend/src/i18n/en.ts)

Compara [es.ts](../apps/desktop/frontend/src/i18n/es.ts) con en.ts. La expresión `keyof typeof es` obtiene las claves disponibles en español. `Record` permite exigir que cada una tenga una traducción de texto. Después busca `tr` en App.svelte para ver cómo se elige el idioma.

## Pruébalo

Cambia a inglés y vuelve a español con una petición abierta. Comprueba que cambian las etiquetas y se conserva el contenido del cuerpo. Los datos que devuelve una API pertenecen al servidor y deben conservar su texto original.

[Índice](README.md) · [Siguiente capítulo](27-accesibilidad.md)
