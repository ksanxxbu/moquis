# 30 · Cómo construir el ejecutable de Linux

Compilar reúne la aplicación de Go con los recursos de la interfaz. Para reconstruirla necesitas Go, Wails v2, Node, pnpm, pkg-config y las bibliotecas de desarrollo de GTK 3 y WebKitGTK 4.1. El script comprueba estas últimas antes de preparar la interfaz.

## Sigue el código en [build.sh](../apps/desktop/build.sh)

Lee el script de arriba abajo. `--frozen-lockfile` instala las versiones registradas. `check` valida el código Svelte y TypeScript. Vite prepara los archivos web. Wails los integra con Go y el último paso coloca el binario en bin/moquis-desktop.

## Pruébalo

Desde la raíz ejecuta `bash apps/desktop/build.sh` y luego `./bin/moquis-desktop`. Si la compilación se detiene, identifica el primer comando que falla. Comprueba las bibliotecas con `pkg-config --modversion gtk+-3.0 webkit2gtk-4.1` si usas los paquetes del sistema.

[Índice](README.md) · [Siguiente capítulo](31-arquitectura-final.md)
