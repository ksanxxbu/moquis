package request // Pertenece al mismo paquete que request.go.

import (
	"bytes"                         // Permite trabajar con secuencias de bytes.
	"context"                       // Recibimos la señal de cancelación.
	"errors"                        // Creamos errores con mensajes sencillos.
	"fmt"                           // Añadimos datos al mensaje de error.
	"golang.org/x/net/publicsuffix" // Restringimos las cookies a dominios permitidos.
	"io"                            // Permite realizar operaciones de lectura y escritura.
	"net/http"                      // Herramientas para realizar peticiones HTTP.
	"net/http/cookiejar"            // Guardamos cookies por cliente.
	"net/url"                       // Permite leer y codificar los parámetros de la URL.
	"strconv"                       // Convertimos el puerto de texto a número.
	"time"                          // Herramientas para trabajar con tiempos.

	"github.com/ksanxxbu/moquis/core/response" // Importa nuestra estructura Response.
)

// Config permite ajustar el cliente. Los valores cero usan los límites predeterminados.
type Config struct {
	Timeout          time.Duration // Tiempo máximo de envío y lectura, por defecto 30 segundos.
	MaxResponseBytes int64         // Límite del cuerpo leído, por defecto 10 MiB.
	MaxRedirects     int           // Saltos permitidos, por defecto 10.
	DisableRedirects bool          // Devuelve la primera respuesta de redirección.
	EnableCookies    bool          // Conserva las cookies en memoria entre peticiones.
}

// Client comparte la configuración y las cookies entre sus peticiones.
type Client struct {
	config Config         // Opciones elegidas al crear el cliente.
	jar    http.CookieJar // Almacén opcional de cookies.
}

// NewClient usa la configuración predeterminada.
func NewClient() *Client {
	return NewClientWithConfig(Config{}) // Dejamos que el constructor aplique los límites.
}

// NewClientWithConfig usa los valores predeterminados para límites iguales o inferiores a cero.
func NewClientWithConfig(config Config) *Client {
	if config.Timeout <= 0 { // Revisamos el tiempo solicitado.
		config.Timeout = 30 * time.Second // Permitimos hasta treinta segundos.
	}
	if config.MaxResponseBytes <= 0 { // Revisamos el tamaño permitido.
		config.MaxResponseBytes = 10 * 1024 * 1024 // Limitamos el cuerpo a diez MiB.
	}
	if config.MaxRedirects <= 0 { // Revisamos el número de saltos.
		config.MaxRedirects = 10 // Evitamos seguir bucles indefinidamente.
	}
	client := &Client{config: config} // Guardamos las opciones ya normalizadas.
	if config.EnableCookies {         // Activamos las cookies solo cuando se solicitan.
		client.jar, _ = cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List}) // Este constructor siempre devuelve un error nil.
	}
	return client // Entregamos el cliente listo para enviar peticiones.
}

// validateURL comprueba el destino antes de abrir una conexión.
func validateURL(target *url.URL) error {
	if target.Scheme != "http" && target.Scheme != "https" { // Aceptamos los dos protocolos web.
		return errors.New("la URL debe empezar con http:// o https://") // Indicamos cómo corregir el protocolo.
	}
	if target.Hostname() == "" { // Comprobamos que haya un servidor, incluso si hay puerto.
		return errors.New("falta el nombre o la dirección IP del servidor") // Explicamos qué falta.
	}
	if port := target.Port(); port != "" { // Revisamos el puerto cuando viene en la URL.
		number, err := strconv.Atoi(port)               // Convertimos los dígitos a un número entero.
		if err != nil || number < 1 || number > 65535 { // Comprobamos el rango de puertos de destino.
			return fmt.Errorf("puerto %s fuera del rango de 1 a 65535", port) // Identificamos el puerto incorrecto.
		}
	}
	return nil // El destino pasó las comprobaciones.
}

// Send prepara y envía una petición HTTP.
func (c *Client) Send(req Request) (*response.Response, error) {

	return c.SendContext(context.Background(), req) // Enviamos sin cancelación manual.
}

// SendContext permite cancelar el envío o la lectura desde quien llama.
func (c *Client) SendContext(ctx context.Context, req Request) (*response.Response, error) {
	// Convertimos nuestro Body en algo que Go pueda leer.
	body := bytes.NewReader(req.Body)

	// Creamos una petición compatible con la biblioteca HTTP de Go.
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, body)

	// Comprobamos si ocurrió algún error al crear la petición.
	if err != nil {
		return nil, err // Devolvemos el error y terminamos la ejecución.
	}

	if err := validateURL(httpReq.URL); err != nil { // Revisamos la URL que Go ya separó en partes.
		return nil, err // Detenemos el envío si el destino es inválido.
	}

	if len(req.QueryParams) > 0 { // Conservamos la URL original si no hay parámetros nuevos.
		query, err := url.ParseQuery(httpReq.URL.RawQuery) // Leemos los parámetros existentes.
		if err != nil {                                    // Detectamos si algún parámetro está mal codificado.
			return nil, err // Evitamos enviar una consulta incompleta.
		}
		for key, value := range req.QueryParams { // Recorremos los parámetros de Moquis.
			query.Set(key, value) // Añadimos la clave o reemplazamos su valor anterior.
		}
		httpReq.URL.RawQuery = query.Encode() // Codificamos los caracteres especiales.
	}

	// Recorremos todas las cabeceras de nuestra petición.
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value) // Añadimos cada cabecera.
	}

	if req.Auth != nil { // Comprobamos si se eligió un método de autenticación.
		req.Auth.Apply(httpReq) // La opción elegida tiene prioridad sobre Authorization manual.
	}

	var redirects []response.Redirect // Cada envío guarda su propio historial.
	client := http.Client{            // Usamos el transporte compartido de Go.
		Timeout: c.config.Timeout, // Incluimos las redirecciones y la lectura en el tiempo máximo.
		Jar:     c.jar,            // Reutilizamos las cookies del cliente.
		CheckRedirect: func(next *http.Request, via []*http.Request) error { // Decidimos si seguimos cada salto.
			if c.config.DisableRedirects { // El usuario quiere inspeccionar la primera respuesta.
				return http.ErrUseLastResponse // Entregamos la respuesta 3xx con su cuerpo.
			}
			if len(via) > c.config.MaxRedirects { // Evitamos exceder el límite de saltos.
				return errors.New("se superó el límite de redirecciones") // Terminamos el envío.
			}
			if err := validateURL(next.URL); err != nil { // También validamos cada destino nuevo.
				return err // Detenemos la redirección inválida.
			}
			redirects = append(redirects, response.Redirect{ // Guardamos el salto que vamos a seguir.
				From:       via[len(via)-1].URL.Redacted(), // Dirección que respondió con la redirección.
				To:         next.URL.Redacted(),            // Dirección de destino.
				StatusCode: next.Response.StatusCode,       // Código que causó el salto.
			})
			return nil // Autorizamos el salto.
		},
	}
	start := time.Now() // Guardamos el instante en que comenzamos.

	// Enviamos la petición HTTP y esperamos la respuesta.
	httpRes, err := client.Do(httpReq)

	// Comprobamos si ocurrió algún error durante el envío.
	if err != nil {
		return nil, err // Devolvemos el error y terminamos.
	}

	// Cerramos el cuerpo de la respuesta cuando termine el método.
	defer httpRes.Body.Close()

	// El lector avisa si el cuerpo supera el límite, incluso sin Content-Length.
	limitedBody := http.MaxBytesReader(nil, httpRes.Body, c.config.MaxResponseBytes)
	resBody, err := io.ReadAll(limitedBody) // Leemos dentro del límite configurado.
	if err != nil {                         // Detectamos exceso de tamaño, cancelación y fallos de lectura.
		return nil, fmt.Errorf("error al leer la respuesta: %w", err) // Conservamos el error original.
	}
	duration := time.Since(start) // Calculamos el tiempo transcurrido.

	// Construimos nuestra propia respuesta de Moquis.
	res := &response.Response{
		Status:      httpRes.Status,                     // Texto completo, por ejemplo 200 OK.
		Protocol:    httpRes.Proto,                      // Versión HTTP usada en la respuesta.
		ContentType: httpRes.Header.Get("Content-Type"), // Tipo de contenido con sus parámetros.
		Redirects:   redirects,                          // Saltos seguidos durante esta petición.
		StatusCode:  httpRes.StatusCode,                 // Guardamos el código HTTP.
		Headers:     httpRes.Header,                     // Guardamos las cabeceras.
		Body:        resBody,                            // Guardamos el contenido leído.
		Duration:    duration,                           // Guardamos el tiempo transcurrido.
		Size:        int64(len(resBody)),                // Calculamos el tamaño en bytes.
	}

	// Devolvemos la respuesta sin errores.
	return res, nil
}
