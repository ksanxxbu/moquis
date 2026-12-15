#!/usr/bin/env bash
# Compila desde cualquier carpeta y detiene el proceso ante un error.
set -euo pipefail
cd "$(dirname "$0")" # Seleccionamos el proyecto Wails.
sdk="$HOME/.cache/moquis-sdk/usr" # Alternativa local si faltan cabeceras del sistema.
if ! pkg-config --exists gtk+-3.0 webkit2gtk-4.1 && [[ -d "$sdk" ]]; then
  export PKG_CONFIG_PATH="$sdk/lib/x86_64-linux-gnu/pkgconfig:$sdk/share/pkgconfig" # Activamos las cabeceras locales.
fi
pkg-config --exists gtk+-3.0 webkit2gtk-4.1 || { echo 'Faltan libgtk-3-dev y libwebkit2gtk-4.1-dev' >&2; exit 1; } # Comprobamos GTK.
cd frontend # Abrimos el módulo Svelte.
pnpm install --frozen-lockfile # Restauramos dependencias exactas.
pnpm run check # Validamos los tipos de interfaz.
pnpm run build # Compilamos los recursos.
cd .. # Regresamos al adaptador Go.
wails build -s -skipbindings -tags webkit2_41 # Usamos el puente tipado propio y el frontend ya compilado.
install -Dm755 build/bin/moquis-desktop ../../bin/moquis-desktop # Publicamos el ejecutable local.
