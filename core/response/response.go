package response // Agrupa el código relacionado con las respuestas HTTP.

import "time" // Permite trabajar con tiempos y duraciones.

// Redirect describe un salto entre dos direcciones.
type Redirect struct {
	From       string // Dirección de origen.
	To         string // Dirección de destino.
	StatusCode int    // Código de redirección.
}

// Response representa los datos de una respuesta HTTP.
type Response struct {
	Status      string              // Estado HTTP completo.
	Protocol    string              // Versión del protocolo.
	ContentType string              // Valor de la cabecera Content-Type.
	Redirects   []Redirect          // Redirecciones seguidas en orden.
	StatusCode  int                 // Código de estado HTTP.
	Headers     map[string][]string // Cabeceras recibidas del servidor.
	Body        []byte              // Contenido recibido del servidor.
	Duration    time.Duration       // Tiempo que tardó la petición completa.
	Size        int64               // Tamaño del cuerpo en bytes.
}
