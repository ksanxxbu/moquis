package main // Probamos el adaptador sin depender de una pantalla.
import (
	"net/http"          // Protocolo del servidor de pruebas.
	"net/http/httptest" // Servidor local.
	"testing"           // Verificamos el comportamiento.
)

func TestDesktop(t *testing.T) { // Probamos envío, retención, historial y cancelación.
	t.Setenv("MOQUIS_HOME", t.TempDir())                                                         // Aislamos el historial.
	a := newApp()                                                                                // Adaptador independiente.
	a.ctx = t.Context()                                                                          // Usamos el ciclo de vida del test.
	started := make(chan struct{})                                                               // Coordinamos la cancelación.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Recibimos peticiones locales.
		if r.URL.Path == "/slow" {
			close(started)
			<-r.Context().Done()
			return
		} // Esperamos la cancelación.
		if r.URL.Query().Get("name") != "Ana" || r.Header.Get("Authorization") != "Basic YTpi" {
			t.Error("Datos incorrectos")
		} // Verificamos plantilla y autenticación.
		w.Write([]byte("Hola")) // Enviamos una respuesta conocida.
	}))
	defer server.Close()                                                                                                // Cerramos el servidor.
	in := Input{ID: "1", Tab: "a", Max: 1, Hops: 2, Timeout: 3, Basic: "a:b", Values: map[string]string{"name": "Ana"}} // Configuramos el cliente.
	in.Template.Method = "GET"                                                                                          // Elegimos el método.
	in.Template.URL = server.URL                                                                                        // Usamos la API local.
	in.Template.Query = []string{"name={{name}}"}                                                                       // Probamos variables.
	res, err := a.Send(in)                                                                                              // Ejecutamos el motor.
	if err != nil || res["body"] != "Hola" || a.Body("1") != "Hola" {
		t.Fatal(err, res)
	} // Revisamos la respuesta.
	a.Release("1") // Soltamos los bytes.
	if a.Body("1") != "" {
		t.Fatal("Respuesta retenida")
	} // Confirmamos la limpieza.
	rows, err := a.History("GET", 50) // Consultamos el historial.
	if err != nil || len(rows) != 1 {
		t.Fatal(err, rows)
	} // Esperamos una fila.
	in.Template.URL += "/slow"                        // Simulamos una espera.
	done := make(chan error, 1)                       // Recibimos el error asíncrono.
	go func() { _, err := a.Send(in); done <- err }() // Enviamos sin bloquear el test.
	<-started                                         // Esperamos la conexión.
	a.Cancel(in.ID)                                   // Interrumpimos esta petición.
	if err := <-done; err == nil || err.Error() != "CANCEL" {
		t.Fatal(err)
	} // Comprobamos el código.
}
func TestFiles(t *testing.T) { // Comprobamos la protección de archivos.
	a := newApp()                                // Abrimos un proyecto aislado.
	a.workspace = t.TempDir()                    // Evitamos cambios en la carpeta real.
	rev, err := a.Write("demo/a.json", "{}", "") // Creamos la primera versión.
	if err != nil {
		t.Fatal(err)
	} // Verificamos la creación.
	if _, err = a.Write("demo/a.json", "{ }", rev); err != nil {
		t.Fatal(err)
	} // Guardamos una edición.
	if _, err = a.Write("demo/a.json", "{}", rev); err == nil {
		t.Fatal("Conflicto ignorado")
	} // Rechazamos una versión antigua.
	if _, err = a.Write("../escape.json", "{}", ""); err == nil {
		t.Fatal("Ruta externa aceptada")
	} // Impedimos salir del proyecto.
}
