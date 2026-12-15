package main // Probamos la persistencia desde la CLI.

import (
	"fmt"               // Preparamos el archivo de entorno.
	"io"                // Escribimos respuestas locales.
	"net/http"          // Comprobamos las peticiones.
	"net/http/httptest" // Simulamos la API.
	"os"                // Leemos archivos temporales.
	"path/filepath"     // Construimos rutas aisladas.
	"strings"           // Examinamos la salida.
	"sync/atomic"       // Contamos envíos entre tareas concurrentes.
	"testing"           // Ejecutamos las pruebas.
)

// TestHistory prueba ejecuciones consecutivas sin tocar datos reales.
func TestHistory(t *testing.T) {
	home := t.TempDir()                                                                          // Reservamos una carpeta privada.
	t.Setenv("MOQUIS_HOME", home)                                                                // Aislamos la base.
	server := httptest.NewServer(http.NotFoundHandler())                                         // Generamos respuestas 404 válidas.
	defer server.Close()                                                                         // Cerramos el servidor.
	if _, err := runCLI("get", server.URL+"/privado?token=oculto", "--no-history"); err != nil { // Probamos el modo privado.
		t.Fatal(err) // Informamos del error.
	}
	if _, err := os.Stat(filepath.Join(home, "history.db")); !os.IsNotExist(err) { // Comprobamos que no se creó la base.
		t.Fatal("Se creó el historial en modo privado") // Registramos el fallo.
	}
	for _, method := range []string{"get", "post"} { // Simulamos dos ejecuciones separadas.
		if _, err := runCLI(method, server.URL+"/privado?token=oculto", "--bearer", "oculto", "-b", "oculto"); err != nil { // Enviamos datos de prueba.
			t.Fatal(err) // Mostramos el fallo.
		}
	}
	out, err := runCLI("history", "-n", "1")                                                                           // Recuperamos la última fila.
	if err != nil || !strings.Contains(out, "POST") || !strings.Contains(out, "404") || strings.Contains(out, "GET") { // Revisamos límite y orden.
		t.Fatalf("Historial inesperado: %q %v", out, err) // Mostramos el resultado.
	}
	data, err := os.ReadFile(filepath.Join(home, "history.db"))                                              // Revisamos el archivo real.
	if err != nil || strings.Contains(string(data), "oculto") || strings.Contains(string(data), "privado") { // Buscamos información omitida.
		t.Fatal("Falló la comprobación de privacidad") // Evitamos imprimir datos de la base.
	}
	if _, err := runCLI("history", "clear"); err == nil { // Intentamos borrar sin confirmar.
		t.Fatal("Faltó la confirmación") // Registramos el fallo.
	}
	if _, err := runCLI("history", "clear", "--yes"); err != nil { // Vaciamos la base temporal.
		t.Fatal(err) // Indicamos el error.
	}
	if out, err := runCLI("history"); err != nil || !strings.Contains(out, "vacío") { // Confirmamos el resultado.
		t.Fatal("Quedaron registros") // Marcamos el fallo.
	}
}

// TestCollections ejecuta plantillas contra un servidor local.
func TestCollections(t *testing.T) {
	dir := t.TempDir()                                                                           // Aislamos todas las plantillas.
	t.Setenv("MOQUIS_HOME", dir)                                                                 // Aislamos también SQLite.
	var calls atomic.Int32                                                                       // Contamos las peticiones recibidas.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Comprobamos las variables.
		calls.Add(1)                                                                                       // Registramos cada envío real.
		if r.URL.Path == "/b" && (r.Header.Get("X-Name") != "Ana" || r.URL.Query().Get("name") != "Ana") { // Revisamos cabecera y parámetro.
			t.Error("Faltan valores del entorno") // Señalamos el fallo.
		}
		io.WriteString(w, r.URL.Path) // Respondemos con la ruta para comprobar el orden.
	}))
	defer server.Close()                                                                                            // Cerramos la API temporal.
	folder := filepath.Join(dir, "users")                                                                           // Elegimos una colección.
	first := filepath.Join(folder, "01")                                                                            // Primera petición.
	second := filepath.Join(folder, "02")                                                                           // Segunda petición.
	env := filepath.Join(dir, "local.json")                                                                         // Separamos el entorno de la colección.
	if err := os.WriteFile(env, []byte(fmt.Sprintf(`{"baseURL":%q,"name":"Ana"}`, server.URL)), 0600); err != nil { // Definimos las variables locales.
		t.Fatal(err) // Indicamos el fallo de escritura.
	}
	if _, err := runCLI("save", second, "GET", "{{baseURL}}/b", "-H", "X-Name: {{name}}", "-q", "name={{name}}"); err != nil { // Guardamos la plantilla con variables.
		t.Fatal(err) // Mostramos el error.
	}
	if _, err := runCLI("save", first, "GET", server.URL+"/a"); err != nil { // Creamos la primera petición después.
		t.Fatal(err) // Mostramos el fallo.
	}
	if _, err := runCLI("save", first, "GET", server.URL+"/otro"); err == nil { // Protegemos las plantillas existentes.
		t.Fatal("Se sobrescribió la plantilla") // Indicamos el fallo.
	}
	if _, err := runCLI("collection", "run", folder); err == nil || calls.Load() != 0 { // Verificamos la validación previa de variables.
		t.Fatal("Se inició un lote incompleto") // Evitamos envíos parciales.
	}
	if out, err := runCLI("run", second, "--env", env); err != nil || out != "/b" { // Ejecutamos una sola plantilla.
		t.Fatalf("Petición individual: %q %v", out, err) // Mostramos el resultado.
	}
	if out, err := runCLI("collection", "run", folder, "--env", env); err != nil || out != "/a\n/b\n" { // Revisamos el orden alfabético.
		t.Fatalf("Lote: %q %v", out, err) // Mostramos el resultado.
	}
}
