package request // Probamos el paquete request.

import (
	"net/http"          // Herramientas para trabajar con HTTP.
	"net/http/httptest" // Permite crear servidores temporales.
	"testing"           // Herramientas para realizar pruebas.
)

// TestSendGET comprueba el envío de una petición GET.
func TestSendGET(t *testing.T) {

	// Creamos un servidor HTTP temporal.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Establecemos el código de respuesta 200.
		w.WriteHeader(http.StatusOK)

		// Respondemos con el texto Hola.
		w.Write([]byte("Hola"))
	}))

	// Cerramos el servidor al finalizar la prueba.
	defer server.Close()


	// Creamos nuestro cliente HTTP de Moquis.
	client := NewClient()

	// Creamos la petición que enviaremos.
	req := Request{
		Method: "GET",      // Indicamos el método HTTP.
		URL:    server.URL, // Utilizamos la dirección del servidor temporal.
	}
	// Enviamos la petición utilizando nuestro motor HTTP.
	res, err := client.Send(req)

	// Comprobamos si ocurrió algún error.
	if err != nil {
		t.Fatal(err) // Detenemos la prueba y mostramos el error.
	}
	// Comprobamos que recibimos un código 200.
	if res.StatusCode != http.StatusOK {
		t.Errorf("Esperaba 200, recibí %d", res.StatusCode) // Mostramos el código recibido.
	}
	// Comprobamos que el contenido recibido sea Hola.
	if string(res.Body) != "Hola" {
		t.Errorf("Esperaba Hola, recibí %s", res.Body) // Mostramos el contenido recibido.
	}
	// Comprobamos que el cuerpo tenga cuatro bytes.
	if res.Size != 4 {
		t.Errorf("Esperaba 4 bytes, recibí %d", res.Size) // Mostramos el tamaño recibido.
	}
}
