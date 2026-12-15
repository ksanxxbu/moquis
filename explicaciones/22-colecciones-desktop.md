# 22 · Carpetas, plantillas y conflictos

Una colección es una carpeta con archivos JSON. La barra lateral muestra su contenido. Al abrir una petición, Moquis lee el texto y obtiene una huella calculada a partir del contenido, llamada revisión.

## Sigue el código en [files.go](../apps/desktop/files.go)

En `Read` y `Write`, sigue la revisión. Al guardar comparamos la huella inicial con el archivo actual para detectar cambios hechos desde otro editor. El archivo temporal permite preparar el nuevo contenido antes de reemplazar la versión anterior. `os.OpenRoot` limita las operaciones a la carpeta elegida.

## Pruébalo

Usa Ctrl+Shift+S para crear una copia de práctica. Modifícala en Moquis y cambia también la copia desde otro editor. Intenta guardar en Moquis. Ante el conflicto, conserva ambas versiones guardando tu trabajo con otro nombre.

[Índice](README.md) · [Siguiente capítulo](23-entornos-desktop.md)
