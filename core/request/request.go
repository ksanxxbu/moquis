package request // Indica que este archivo pertenece al paquete request.

import "github.com/ksanxxbu/moquis/core/auth" // Usamos los métodos de autenticación de Moquis.

// Request representa una petición HTTP.
type Request struct {
	Method      string             // Guarda el método HTTP de la petición.
	URL         string             // Guarda la dirección a la que enviaremos la petición.
	QueryParams map[string]string  // Añade parámetros o reemplaza los de la URL con la misma clave.
	Headers     map[string]string  // Guarda las cabeceras HTTP y sus valores.
	Auth        auth.Authenticator // Permite elegir Bearer, Basic o dejar el campo vacío.
	Body        []byte             // Guarda el contenido que enviaremos en la petición.
}
