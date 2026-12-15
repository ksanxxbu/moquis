//go:build production

package main // Recursos integrados en el ejecutable final.

import "embed" // Empaquetamos los archivos compilados.

//go:embed all:frontend/dist
var assets embed.FS // Interfaz disponible sin Vite.
