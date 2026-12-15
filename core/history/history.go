package history // Describe qué recordamos de un envío.

import "time" // Representamos la fecha y la duración.

// Entry contiene solo los datos que mostramos en el historial.
type Entry struct {
	At       time.Time     // Instante de inicio del envío.
	Method   string        // Método HTTP utilizado.
	Origin   string        // Protocolo y servidor sin credenciales, ruta ni consulta.
	Status   int           // Código HTTP o cero cuando el envío falla.
	Duration time.Duration // Tiempo transcurrido hasta recibir la respuesta o el error.
	Size     int64         // Bytes leídos correctamente.
}
