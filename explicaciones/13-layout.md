# 13 · Cómo se reparte el espacio

Flexbox organiza elementos en una dirección. En una fila, el editor y la respuesta quedan lado a lado. Con `flex-direction: column` pasan a ocupar una columna. Grid sirve para definir pistas de filas o columnas, por ejemplo en los formularios.

## Sigue el código en [style.css](../apps/desktop/frontend/src/style.css)

Busca `--ratio`. Al arrastrar el separador se cambia una proporción. La expresión `clamp(320px, var(--ratio), calc(100% - 325px))` establece un mínimo, un ancho deseado y un máximo que deja espacio para el vecino.

## Pruébalo

Arrastra el separador, haz doble clic para restablecerlo y cambia al modo apilado. Reduce el ancho de la ventana. Fíjate en qué dirección se reparte ahora el espacio.

[Índice](README.md) · [Siguiente capítulo](14-componentes.md)
