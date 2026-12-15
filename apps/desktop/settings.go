package main // Conservamos únicamente preferencias y referencias de sesión.

import (
	"encoding/json"                            // Convertimos la configuración local.
	"github.com/wailsapp/wails/v2/pkg/runtime" // Consultamos la geometría nativa.
	"os"                                       // Guardamos de forma atómica.
	"path/filepath"                            // Construimos rutas del perfil.
)

type session struct { // Documento privado del escritorio.
	Data   json.RawMessage // Preferencias de interfaz y rutas.
	Width  int             // Ancho previo.
	Height int             // Alto previo.
	X      int             // Posición horizontal.
	Y      int             // Posición vertical.
}

func (a *App) Settings() string { // Restauramos la ventana al iniciar.
	dir, err := profile() // Localizamos la cuenta.
	if err != nil {
		return "{}"
	} // Usamos preferencias iniciales.
	data, err := os.ReadFile(filepath.Join(dir, "desktop.json")) // Recuperamos la sesión.
	var s session                                                // Preparamos la lectura.
	if err != nil || json.Unmarshal(data, &s) != nil || len(s.Data) == 0 {
		return "{}"
	} // Admitimos perfiles nuevos.
	screens, _ := runtime.ScreenGetAll(a.ctx) // Comprobamos que siga visible.
	for _, screen := range screens {          // Evaluamos la pantalla actual.
		if screen.IsCurrent && s.Width >= 900 && s.Height >= 600 && s.Width <= screen.Size.Width && s.Height <= screen.Size.Height {
			runtime.WindowSetSize(a.ctx, s.Width, s.Height) // Restauramos dimensiones válidas.
			if s.X >= 0 && s.Y >= 0 && s.X+s.Width <= screen.Size.Width && s.Y+s.Height <= screen.Size.Height {
				runtime.WindowSetPosition(a.ctx, s.X, s.Y)
			} // Conservamos el área visible.
			break // Finalizamos la búsqueda.
		}
	}
	return string(s.Data) // Devolvemos los ajustes de lectura.
}
func (a *App) SaveSettings(data string) error { // Guardamos antes de cerrar.
	dir, err := profile() // Obtenemos la ubicación oficial.
	if err != nil {
		return err
	} // Avisamos si falta acceso.
	s := session{Data: json.RawMessage(data)}        // Recibimos únicamente los campos autorizados por la interfaz.
	s.Width, s.Height = runtime.WindowGetSize(a.ctx) // Leemos el tamaño actual.
	s.X, s.Y = runtime.WindowGetPosition(a.ctx)      // Leemos la posición actual.
	content, err := json.Marshal(s)                  // Verificamos el JSON.
	if err != nil {
		return err
	} // Evitamos guardar documentos inválidos.
	f, err := os.CreateTemp(dir, ".session-*") // Usamos un archivo privado.
	if err != nil {
		return err
	} // Comprobamos permisos.
	defer os.Remove(f.Name()) // Retiramos temporales fallidos.
	_, err = f.Write(content) // Guardamos la sesión completa.
	closeErr := f.Close()     // Cerramos antes de publicar.
	if err != nil {
		return err
	} // Propagamos errores de escritura.
	if closeErr != nil {
		return closeErr
	} // Propagamos errores de cierre.
	return os.Rename(f.Name(), filepath.Join(dir, "desktop.json")) // Sustituimos la versión anterior.
}
