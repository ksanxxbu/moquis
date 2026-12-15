package main // Punto de entrada de escritorio.

import (
	"context"                                              // Gestionamos la ventana.
	_ "embed"                                              // Empaquetamos los recursos.
	"github.com/ksanxxbu/moquis/core/request"              // Reutilizamos clientes.
	"github.com/wailsapp/wails/v2"                         // Iniciamos Wails.
	"github.com/wailsapp/wails/v2/pkg/options"             // Configuramos la ventana.
	"github.com/wailsapp/wails/v2/pkg/options/assetserver" // Servimos los recursos internos.
	"github.com/wailsapp/wails/v2/pkg/options/linux"       // Configuramos el icono de Linux.
	"github.com/wailsapp/wails/v2/pkg/runtime"             // Comunicamos eventos a Svelte.
	"log"                                                  // Comunicamos fallos de inicio.
	"sync"                                                 // Protegemos el estado concurrente.
)

//go:embed build/appicon.png
var icon []byte // Icono local.

// App conecta el escritorio con Go.
type App struct {
	ctx       context.Context               // Contexto de ventana.
	mu        sync.Mutex                    // Serializa operaciones sobre mapas.
	active    map[string]context.CancelFunc // Una cancelación por envío.
	bodies    map[string][]byte             // Bytes originales de cada respuesta.
	clients   map[string]*request.Client    // Sesiones de cookies por pestaña.
	configs   map[string]request.Config     // Opciones de las sesiones.
	workspace string                        // Carpeta elegida mediante el diálogo nativo.
	files     sync.Mutex                    // Evita escrituras simultáneas.
	closing   bool                          // Permite cerrar tras confirmar.
	ready     bool                          // Evita bloquear el cierre durante la carga.
}

func newApp() *App { // Preparamos registros vacíos.
	return &App{active: make(map[string]context.CancelFunc), bodies: make(map[string][]byte), clients: make(map[string]*request.Client), configs: make(map[string]request.Config)} // Iniciamos el adaptador.
}
func main() { // Arrancamos la aplicación de escritorio.
	app := newApp()                // Compartimos un adaptador.
	err := wails.Run(&options.App{ // Creamos la ventana.
		Title: "Moquis", Width: 1440, Height: 900, MinWidth: 900, MinHeight: 600, // Tamaño inicial y mínimo.
		Linux:            &linux.Options{Icon: icon},                  // Identidad de la ventana.
		BackgroundColour: options.NewRGB(16, 20, 22),                  // Evitamos un destello blanco al abrir.
		AssetServer:      &assetserver.Options{Assets: assets},        // Cargamos recursos locales.
		OnStartup:        func(ctx context.Context) { app.ctx = ctx }, // Guardamos el contexto.
		OnBeforeClose: func(ctx context.Context) bool { // Consultamos borradores pendientes.
			app.mu.Lock()         // Sincronizamos el cierre.
			defer app.mu.Unlock() // Liberamos el bloqueo.
			if app.closing || !app.ready {
				return false
			} // Permitimos cerrar.
			runtime.EventsEmit(ctx, "close-request") // Preguntamos al frontend.
			return true                              // Esperamos confirmación.
		},
		Bind: []interface{}{app}, // Publicamos los métodos del adaptador.
	})
	if err != nil {
		log.Fatal(err)
	} // Explicamos el error al iniciar.
}
func (a *App) Ready() string { // Registramos que la UI escucha eventos.
	a.mu.Lock()                   // Protegemos la bandera.
	defer a.mu.Unlock()           // Liberamos el registro.
	a.ready = true                // Activamos la protección de cierre.
	return "Moquis Desktop · dev" // Identificamos la compilación.
}
func (a *App) Quit() { // Cerramos después de revisar los borradores.
	a.mu.Lock()      // Accedemos a las operaciones en curso.
	a.closing = true // Evitamos repetir el diálogo.
	for _, cancel := range a.active {
		cancel()
	} // Interrumpimos todos los envíos.
	a.mu.Unlock()       // Permitimos finalizar las tareas.
	runtime.Quit(a.ctx) // Cerramos Wails.
}
