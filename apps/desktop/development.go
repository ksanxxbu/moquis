//go:build !production

package main // Recursos de desarrollo y pruebas.

import "os" // Leemos los archivos generados localmente.

var assets = os.DirFS("frontend/dist") // Las pruebas de Go pueden ejecutarse antes de compilar Svelte.
