package auth // Preparamos la autenticación de las peticiones.

import "net/http" // Usamos las peticiones HTTP de Go.

// Authenticator describe cómo añadir credenciales a una petición.
type Authenticator interface {
	Apply(req *http.Request) // Modifica la petición que se enviará.
}

// Bearer guarda el token sin el prefijo Bearer.
type Bearer struct {
	Token string // Token entregado por la API.
}

// Apply añade el token a la cabecera de autorización.
func (b Bearer) Apply(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+b.Token) // Separamos el prefijo y el token con un espacio.
}

// Basic guarda las credenciales del usuario.
type Basic struct {
	Username string // Nombre de usuario.
	Password string // Contraseña del usuario.
}

// Apply prepara la cabecera Basic con la biblioteca de Go.
func (b Basic) Apply(req *http.Request) {
	req.SetBasicAuth(b.Username, b.Password) // Go codifica el usuario y la contraseña en Base64.
}
