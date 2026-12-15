package main // Traduce los argumentos de Cobra.
import (
	"errors"                                  // Explicamos opciones inválidas.
	"github.com/ksanxxbu/moquis/core/request" // Devolvemos el modelo del motor.
	"github.com/ksanxxbu/moquis/services"     // Preparamos peticiones compartidas.
)

func (o options) prepare(method, address string) (request.Request, error) { // Validamos límites de la terminal.
	if o.timeout <= 0 || o.maxRedirects <= 0 || o.maxBytes <= 0 { // Evitamos valores ambiguos.
		return request.Request{}, errors.New("--timeout, --max-redirects y --max-bytes deben ser positivos") // Indicamos qué revisar.
	}
	input := services.Input{Body: o.body, Header: o.header, Query: o.query, Cookie: o.cookie, Bearer: o.bearer, Basic: o.basic} // Traducimos los campos.
	return input.Prepare(method, address)                                                                                       // Aplicamos las mismas reglas que Desktop.
}
