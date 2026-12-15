package collection // Representamos una petición reutilizable en una colección.

import (
	"fmt"    // Explicamos qué variable falta.
	"regexp" // Identificamos las referencias entre llaves.
)

// Template guarda únicamente los campos editables de una petición.
type Template struct {
	Timeout int    `json:"timeout,omitempty"` // Segundos de espera.
	Max     int    `json:"max,omitempty"`     // Tamaño en MiB.
	Hops    int    `json:"hops,omitempty"`    // Redirecciones permitidas.
	Stop    bool   `json:"stop,omitempty"`    // Detener saltos.
	Cookies bool   `json:"cookies,omitempty"` // Activar cookies.
	Private bool   `json:"private,omitempty"` // Omitir el historial.
	Basic   string `json:"basic,omitempty"`   // Referencias para autenticación básica.

	Method  string   `json:"method"`            // Método HTTP elegido.
	URL     string   `json:"url"`               // Dirección con variables opcionales.
	Headers []string `json:"headers,omitempty"` // Cabeceras de la plantilla.
	Query   []string `json:"query,omitempty"`   // Parámetros de consulta.
	Body    string   `json:"body,omitempty"`    // Cuerpo de texto.
}

var placeholder = regexp.MustCompile(`\{\{[a-zA-Z_][a-zA-Z_0-9]*\}\}`) // Reconocemos nombres como {{baseURL}}.

// Resolve sustituye variables una vez, sin interpretar los valores como nuevas plantillas.
func (t *Template) Resolve(values map[string]string) error {
	var missing error                     // Conservamos el primer nombre desconocido.
	expand := func(input string) string { // Reutilizamos el mismo reemplazo en cada campo.
		return placeholder.ReplaceAllStringFunc(input, func(match string) string { // Procesamos cada referencia.
			key := match[2 : len(match)-2] // Retiramos los dos pares de llaves.
			value, ok := values[key]       // Diferenciamos una variable vacía de una ausente.
			if !ok && missing == nil {     // Informamos antes de enviar datos.
				missing = fmt.Errorf("falta la variable %s en el entorno", key) // Identificamos la clave pendiente.
			}
			return value // Insertamos el valor literal.
		})
	}
	t.Basic = expand(t.Basic)        // Resolvemos referencias opcionales.
	t.URL = expand(t.URL)            // Resolvemos el destino.
	t.Body = expand(t.Body)          // Resolvemos el cuerpo de texto.
	for i, line := range t.Headers { // Recorremos las cabeceras.
		t.Headers[i] = expand(line) // Sustituimos las variables de esta cabecera.
	}
	for i, line := range t.Query { // Recorremos los parámetros.
		t.Query[i] = expand(line) // Dejamos la codificación al motor HTTP.
	}
	return missing // Devolvemos nil si encontramos todas las claves.
}
