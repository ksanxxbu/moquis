package services // Conectamos la terminal con el historial local.

import (
	"context"      // Controla la duración de las consultas.
	"database/sql" // Representa la conexión a SQLite.
	// Explica las opciones incorrectas.
	// Muestra los resultados.
	"net/url"       // Separa el servidor del resto de la URL.
	"os"            // Localiza la carpeta del usuario.
	"path/filepath" // Construye rutas del sistema.
	// Convierte el estado a texto.
	// Alinea las columnas en la terminal.
	"time" // Mide los envíos fallidos.

	"github.com/ksanxxbu/moquis/core/history"   // Describe los datos permitidos.
	"github.com/ksanxxbu/moquis/core/request"   // Identifica la petición.
	"github.com/ksanxxbu/moquis/core/response"  // Consulta el resultado.
	"github.com/ksanxxbu/moquis/storage/sqlite" // Lee y escribe el historial.
	// Registra el comando history.
)

// OpenHistory elige una base de datos privada para esta cuenta.
func OpenHistory(ctx context.Context) (*sql.DB, error) {
	base, err := os.UserConfigDir() // Respetamos la ubicación de configuración del sistema.
	if err != nil {                 // Comprobamos la ruta de usuario.
		return nil, err // Informamos del fallo.
	}
	dir := filepath.Join(base, "moquis")                  // Separamos los datos de Moquis.
	if custom := os.Getenv("MOQUIS_HOME"); custom != "" { // Permitimos separar perfiles y pruebas.
		dir = custom // Usamos la carpeta indicada.
	}
	if err := os.MkdirAll(dir, 0700); err != nil { // Solo el propietario puede entrar en la carpeta nueva.
		return nil, err // Avisamos si no se pudo crear.
	}
	return sqlite.Open(ctx, filepath.Join(dir, "history.db")) // Abrimos la misma base desde cualquier carpeta.
}

// RecordHistory evita guardar cuerpos, credenciales, rutas y consultas.
func RecordHistory(ctx context.Context, req request.Request, res *response.Response, start time.Time) error {
	target, err := url.Parse(req.URL)                                                                   // Extraemos únicamente el origen.
	if err != nil || target.Hostname() == "" || (target.Scheme != "http" && target.Scheme != "https") { // Descartamos entradas sin un origen web.
		return nil // Evitamos registrar texto inválido.
	}
	entry := history.Entry{ // Preparamos el resumen del intento.
		At:       start,                               // Guardamos el momento del envío.
		Method:   req.Method,                          // Guardamos el método elegido.
		Origin:   target.Scheme + "://" + target.Host, // Omitimos usuario, contraseña, ruta y parámetros.
		Duration: time.Since(start),                   // Medimos también los fallos sin respuesta.
	}
	if res != nil { // Una respuesta HTTP incluye estado y tamaño.
		entry.Status = res.StatusCode // Conservamos también los estados 404 y 500.
		entry.Duration = res.Duration // Usamos la medida del motor.
		entry.Size = res.Size         // Guardamos el número de bytes.
	}
	db, err := OpenHistory(ctx) // Abrimos SQLite después del envío.
	if err != nil {             // Comprobamos el acceso local.
		return err // Dejamos que la CLI avise.
	}
	defer db.Close()                     // Cerramos la conexión de esta ejecución.
	return sqlite.Record(ctx, db, entry) // Guardamos solo el resumen.
}
