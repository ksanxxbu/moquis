package sqlite // Conservamos el historial local de Moquis.

import (
	"context"      // Permite cancelar una consulta.
	"database/sql" // Proporciona las operaciones de base de datos.
	"net/url"      // Codifica la ruta local de SQLite.
	"time"         // Reconstruye la fecha guardada.

	"github.com/ksanxxbu/moquis/core/history" // Compartimos el modelo con la CLI.
	_ "modernc.org/sqlite"                    // Registra el controlador SQLite en database/sql.
)

// Open prepara el archivo y crea la tabla durante el primer uso.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	location := url.URL{Scheme: "file", Path: path, RawQuery: "_pragma=busy_timeout(2000)"} // Esperamos brevemente si otro proceso escribe.
	db, err := sql.Open("sqlite", location.String())                                        // Abrimos el archivo de la aplicación.
	if err != nil {                                                                         // Comprobamos el controlador y la ruta.
		return nil, err // Informamos del fallo.
	}
	// Guardamos los tiempos en nanosegundos para conservar la precisión de Go.
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS history (
 id INTEGER PRIMARY KEY,
 started_ns INTEGER NOT NULL,
 method TEXT NOT NULL,
 origin TEXT NOT NULL,
 status INTEGER NOT NULL,
 duration_ns INTEGER NOT NULL,
 size INTEGER NOT NULL
 )`)
	if err != nil { // Revisamos la creación de la tabla.
		db.Close()      // Liberamos la conexión incompleta.
		return nil, err // Propagamos el error de SQLite.
	}
	return db, nil // Entregamos la conexión preparada.
}

// Record añade un envío con parámetros separados del texto SQL.
func Record(ctx context.Context, db *sql.DB, e history.Entry) error {
	const insert = "INSERT INTO history(started_ns,method,origin,status,duration_ns,size) VALUES(?,?,?,?,?,?)"             // Cada signo recibe un valor.
	_, err := db.ExecContext(ctx, insert, e.At.UnixNano(), e.Method, e.Origin, e.Status, e.Duration.Nanoseconds(), e.Size) // Insertamos la fila.
	return err                                                                                                             // Comunicamos si se guardó.
}

// Recent recupera los últimos envíos, empezando por el más reciente.
func Recent(ctx context.Context, db *sql.DB, limit int) ([]history.Entry, error) {
	const query = "SELECT started_ns,method,origin,status,duration_ns,size FROM history ORDER BY started_ns DESC,id DESC LIMIT ?" // Ordenamos por fecha y desempata el identificador.
	rows, err := db.QueryContext(ctx, query, limit)                                                                               // Pedimos solo las filas visibles.
	if err != nil {                                                                                                               // Revisamos el resultado de la consulta.
		return nil, err // Devolvemos el error.
	}
	defer rows.Close()          // Liberamos los resultados al terminar.
	var entries []history.Entry // Reunimos los envíos.
	for rows.Next() {           // Avanzamos una fila.
		var entry history.Entry                                                                                                // Preparamos el registro actual.
		var started int64                                                                                                      // Recibimos la fecha numérica.
		if err := rows.Scan(&started, &entry.Method, &entry.Origin, &entry.Status, &entry.Duration, &entry.Size); err != nil { // Copiamos cada columna.
			return nil, err // Detenemos la lectura si una columna es inválida.
		}
		entry.At = time.Unix(0, started) // Convertimos los nanosegundos en fecha local.
		entries = append(entries, entry) // Añadimos el registro a la lista.
	}
	return entries, rows.Err() // Incluimos cualquier fallo al recorrer las filas.
}

// Clear vacía la tabla de historial en una única operación.
func Clear(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "DELETE FROM history") // Eliminamos los registros existentes.
	return err                                           // Comunicamos el resultado.
}

// Search filtra y pagina los registros del escritorio.
func Search(ctx context.Context, db *sql.DB, filter string, limit int) ([]map[string]any, error) {
	rows, err := db.QueryContext(ctx, `SELECT id,started_ns,method,origin,status,duration_ns,size FROM history WHERE (method || ' ' || origin || ' ' || status || ' ' || date(started_ns/1000000000,'unixepoch','localtime')) LIKE ? ORDER BY started_ns DESC,id DESC LIMIT ?`, "%"+filter+"%", limit) // Filtramos sin concatenar SQL.
	if err != nil {
		return nil, err
	} // Propagamos fallos de consulta.
	defer rows.Close()           // Liberamos el cursor.
	result := []map[string]any{} // Empezamos sin resultados.
	for rows.Next() {            // Leemos cada registro.
		var id, ns int64    // Recuperamos clave y fecha.
		var e history.Entry // Recibimos las columnas.
		if err := rows.Scan(&id, &ns, &e.Method, &e.Origin, &e.Status, &e.Duration, &e.Size); err != nil {
			return nil, err
		} // Comprobamos los tipos.
		result = append(result, map[string]any{"id": id, "date": time.Unix(0, ns).Format(time.DateTime), "method": e.Method, "url": e.Origin, "status": e.Status, "ms": e.Duration.Milliseconds(), "size": e.Size}) // Exponemos milisegundos.
	}
	return result, rows.Err() // Verificamos el cursor.
}
