package main // Comprobamos los comandos desde Cobra.

import (
	"bytes"             // Capturamos la salida de cada comando.
	"io"                // Escribimos las respuestas locales.
	"net/http"          // Revisamos las cabeceras HTTP.
	"net/http/httptest" // Simulamos la API.
	"os"                // Comprobamos los archivos descargados.
	"path/filepath"     // Construimos rutas temporales.
	"strings"           // Verificamos el texto de versión.
	"testing"           // Registramos los resultados.
)

// runCLI ejecuta un comando con las salidas separadas.
func runCLI(args ...string) (string, error) {
	cmd := newCommand()      // Creamos una ejecución independiente.
	var out bytes.Buffer     // Guardamos los bytes del cuerpo.
	cmd.SetOut(&out)         // Capturamos la respuesta.
	cmd.SetErr(io.Discard)   // Omitimos los detalles de diagnóstico.
	cmd.SetArgs(args)        // Pasamos las opciones de prueba.
	err := cmd.Execute()     // Ejecutamos Cobra.
	return out.String(), err // Devolvemos el resultado.
}

// TestOptions comprueba el recorrido desde la terminal hasta la API.
func TestOptions(t *testing.T) {
	t.Setenv("MOQUIS_HOME", t.TempDir())                                                         // Aislamos el historial de las pruebas.
	const body = `{"id":12345678901234567890}`                                                   // Probamos números grandes.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Inspeccionamos la petición.
		switch r.URL.Path { // Cada ruta comprueba una opción.
		case "/start": // Comprobamos Bearer y las opciones repetidas.
			if r.Header.Get("Authorization") != "Bearer demo" || r.Header.Get("X-Test") != "uno:dos" || r.Header.Get("Accept") != "a,b" { // Conservamos separadores.
				t.Error("Cabeceras incorrectas") // Evitamos imprimir credenciales.
			}
			if r.URL.Query().Get("name") != "A & B" || r.URL.Query().Get("key") != "a=b" { // Verificamos la codificación.
				t.Error("Consulta incorrecta") // Indicamos el fallo.
			}
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "demo"}) // Creamos una sesión.
			http.Redirect(w, r, "/end", 302)                                // Pedimos otra consulta.
			return                                                          // Terminamos la primera respuesta.
		case "/end": // Revisamos la cookie de sesión.
			if c, err := r.Cookie("session"); err != nil || c.Value != "demo" { // Verificamos que se recordó.
				t.Error("Falta la cookie de sesión") // Marcamos el fallo.
			}
		case "/basic": // Revisamos Basic y cookies iniciales.
			user, pass, ok := r.BasicAuth()                                                     // Extraemos las credenciales ficticias.
			if !ok || user != "user" || pass != "a:b" || r.Header.Get("Cookie") != "a=1; b=2" { // Comparamos ambos datos.
				t.Error("Credenciales o cookies incorrectas") // Informamos sin exponer valores.
			}
		}
		io.WriteString(w, body) // Devolvemos JSON compacto.
	}))
	defer server.Close()                                                                                                                                                           // Liberamos el servidor.
	out, err := runCLI("get", server.URL+"/start", "--cookies", "--bearer", "demo", "-H", "X-Test: uno:dos", "-H", "Accept: a,b", "-q", "name=A & B", "-q", "key=a=b", "--pretty") // Seguimos la sesión.
	if err != nil || out != "{\n  \"id\": 12345678901234567890\n}\n" {                                                                                                             // Comprobamos la sangría y los dígitos.
		t.Fatalf("Respuesta inesperada: %q, %v", out, err) // Mostramos el resultado.
	}
	path := filepath.Join(t.TempDir(), "data.json")                                                                        // Reservamos un destino temporal.
	out, err = runCLI("get", server.URL+"/basic", "--basic", "user:a:b", "--cookie", "a=1", "--cookie", "b=2", "-o", path) // Descargamos el cuerpo.
	if err != nil || out != "" {                                                                                           // Solo esperamos salida en disco.
		t.Fatalf("Descarga fallida: %v", err) // Explicamos el fallo.
	}
	if _, err := runCLI("get", server.URL, "--pretty", "-o", path); err == nil { // Intentamos reemplazar el archivo.
		t.Error("Se aceptó un destino ocupado") // Debía rechazarse.
	}
	data, err := os.ReadFile(path)          // Comprobamos el archivo original.
	if err != nil || string(data) != body { // Revisamos todos los bytes.
		t.Error("El archivo guardado cambió") // Indicamos la pérdida de datos.
	}
}

// TestInvalidOptions comprueba que los errores ocurran antes del envío.
func TestInvalidOptions(t *testing.T) {
	t.Setenv("MOQUIS_HOME", t.TempDir())                                                         // Aislamos el historial de las pruebas.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Detectamos cualquier conexión.
		t.Error("Se envió una petición con opciones inválidas") // El comando debía detenerse.
	}))
	defer server.Close()                                                                                                                                                                                                                      // Cerramos el servidor.
	for _, args := range [][]string{{"-H", "mal"}, {"-q", "mal"}, {"--basic", "mal"}, {"--cookie", "mal"}, {"--basic", "a:b", "--bearer", "demo"}, {"--pretty", "--raw"}, {"--max-bytes", "0"}, {"--no-redirects", "--max-redirects", "1"}} { // Variamos las opciones incompatibles.
		if _, err := runCLI(append([]string{"get", server.URL}, args...)...); err == nil { // Esperamos un error.
			t.Errorf("Se aceptó %v", args) // Indicamos el caso fallido.
		}
	}
}

// TestVersion comprueba la versión sin conexión.
func TestVersion(t *testing.T) {
	t.Setenv("MOQUIS_HOME", t.TempDir())                                 // Aislamos el historial de las pruebas.
	out, err := runCLI("version")                                        // Consultamos la versión.
	if err != nil || !strings.Contains(out, "moquis version "+version) { // Revisamos la salida.
		t.Errorf("Versión inesperada: %q", out) // Mostramos el resultado.
	}
}
