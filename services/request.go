package services // Convertimos las opciones de la terminal en una petición.

import (
	"encoding/json" // Reconocemos el cuerpo JSON.
	"errors"        // Explicamos errores de uso.
	"net/http"      // Normalizamos las cabeceras y validamos cookies.
	"strings"       // Separamos nombres y valores.

	"github.com/ksanxxbu/moquis/core/auth"    // Elegimos el tipo de autenticación.
	"github.com/ksanxxbu/moquis/core/request" // Construimos el modelo del motor.
)

// Input reúne los datos que ambas interfaces envían al motor.
type Input struct {
	Body   string   // Texto enviado.
	Header []string // Cabeceras editables.
	Query  []string // Pares de consulta.
	Cookie []string // Cookies iniciales.
	Bearer string   // Token de sesión.
	Basic  string   // Credenciales básicas.
}

// Prepare valida los argumentos antes de usar la red.
func (o Input) Prepare(method, address string) (request.Request, error) {
	req := request.Request{ // Creamos una petición por ejecución.
		Method:      method,                  // Tomamos el método del comando.
		URL:         address,                 // Conservamos la URL original.
		Body:        []byte(o.Body),          // Convertimos el cuerpo a bytes.
		Headers:     make(map[string]string), // Reservamos el mapa de cabeceras.
		QueryParams: make(map[string]string), // Reservamos el mapa de parámetros.
	}
	if json.Valid(req.Body) { // Detectamos JSON antes de aplicar las preferencias manuales.
		req.Headers["Content-Type"] = "application/json" // Sugerimos el tipo automáticamente.
	}
	for _, line := range o.Header { // Procesamos cada cabecera introducida.
		key, value, ok := strings.Cut(line, ":")              // Conservamos los dos puntos posteriores.
		key = http.CanonicalHeaderKey(strings.TrimSpace(key)) // Unificamos mayúsculas y minúsculas.
		if !ok || key == "" {                                 // Exigimos nombre y separador.
			return req, errors.New("usa --header 'Nombre: valor'") // Mostramos un ejemplo.
		}
		req.Headers[key] = strings.TrimSpace(value) // La última cabecera con ese nombre gana.
	}
	for _, pair := range o.Query { // Recorremos los parámetros.
		key, value, ok := strings.Cut(pair, "=") // Conservamos los signos igual del valor.
		if !ok || strings.TrimSpace(key) == "" { // Comprobamos el formato.
			return req, errors.New("usa --query 'clave=valor'") // Indicamos cómo escribir el parámetro.
		}
		req.QueryParams[key] = value // El motor codifica los caracteres especiales.
	}
	for _, pair := range o.Cookie { // Incorporamos las cookies iniciales.
		name, value, ok := strings.Cut(pair, "=")       // Separamos el nombre del contenido.
		cookie := http.Cookie{Name: name, Value: value} // Usamos la representación de Go.
		if !ok || cookie.Valid() != nil {               // Comprobamos que sea una cookie válida.
			return req, errors.New("usa --cookie 'nombre=valor'") // Evitamos mostrar datos privados.
		}
		if req.Headers["Cookie"] != "" { // Respetamos las cookies anteriores.
			req.Headers["Cookie"] += "; " // Separamos los pares según HTTP.
		}
		req.Headers["Cookie"] += cookie.String() // Añadimos esta cookie.
	}
	if o.Bearer != "" { // Usamos un token cuando se proporciona.
		req.Auth = auth.Bearer{Token: o.Bearer} // El motor añade el prefijo.
	}
	if o.Basic != "" { // Leemos las credenciales básicas.
		user, password, ok := strings.Cut(o.Basic, ":") // Permitimos dos puntos en la contraseña.
		if !ok || user == "" {                          // Exigimos un usuario y el separador.
			return req, errors.New("usa --basic 'usuario:contraseña'") // Explicamos el formato.
		}
		req.Auth = auth.Basic{Username: user, Password: password} // Delegamos la codificación en el motor.
	}
	return req, nil // Entregamos una petición lista para enviar.
}
