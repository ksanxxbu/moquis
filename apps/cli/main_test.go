package main // Probamos la entrada de la terminal.

import (
	"bytes"             // Capturamos las dos salidas del comando.
	"io"                // Leemos el cuerpo enviado.
	"net/http"          // Simulamos una API.
	"net/http/httptest" // Creamos un servidor local.
	"strings"           // Revisamos el texto de los detalles.
	"testing"           // Ejecutamos las pruebas.
)

// TestCommands comprueba que Cobra pasa los datos al motor.
func TestCommands(t *testing.T) {
	t.Setenv("MOQUIS_HOME", t.TempDir())                                     // Aislamos el historial de las pruebas.
	for _, name := range []string{"get", "post", "put", "patch", "delete"} { // Recorremos los comandos.
		t.Run(name, func(t *testing.T) { // Probamos cada método por separado.
			body := ""          // Por defecto enviamos una petición vacía.
			if name == "post" { // Comprobamos también el envío de JSON.
				body = `{"name":"Darko"}` // Definimos el contenido esperado.
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Observamos la petición real.
				if r.Method != strings.ToUpper(name) { // Verificamos el método.
					t.Errorf("Método inesperado: %s", r.Method) // Indicamos la diferencia.
				}
				data, err := io.ReadAll(r.Body)         // Leemos lo que recibió el servidor.
				if err != nil || string(data) != body { // Comparamos los bytes enviados.
					t.Error("El cuerpo recibido no coincide") // Registramos el fallo.
				}
				if name == "post" && r.Header.Get("Content-Type") != "application/json" { // Revisamos la detección de JSON.
					t.Error("Falta el tipo JSON") // Avisamos del formato incorrecto.
				}
				io.WriteString(w, "Hola") // Respondemos con un texto conocido.
			}))
			defer server.Close()                                                                    // Apagamos el servidor local.
			var output, details bytes.Buffer                                                        // Separamos la respuesta de los detalles.
			cmd := newCommand()                                                                     // Preparamos una ejecución de la CLI.
			cmd.SetOut(&output)                                                                     // Capturamos el cuerpo.
			cmd.SetErr(&details)                                                                    // Capturamos el estado HTTP.
			cmd.SetArgs([]string{name, server.URL, "--body", body, "--timeout", "5s", "--verbose"}) // Simulamos la terminal.
			if err := cmd.Execute(); err != nil {                                                   // Ejecutamos el comando.
				t.Fatal(err) // Mostramos cualquier error.
			}
			if output.String() != "Hola" || !strings.Contains(details.String(), "200 OK") { // Verificamos ambas salidas.
				t.Error("Se esperaba el cuerpo y el estado en salidas separadas") // Indicamos el fallo.
			}
		})
	}
}
