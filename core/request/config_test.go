package request // Probamos las opciones del motor.

import (
	"context"           // Controlamos la cancelación.
	"errors"            // Identificamos errores aunque estén envueltos.
	"net/http"          // Usamos los códigos y errores HTTP.
	"net/http/httptest" // Creamos servidores locales.
	"strconv"           // Convertimos el código HTTP a texto.
	"testing"           // Ejecutamos las pruebas.
	"time"              // Ajustamos los tiempos de espera.
)

// TestResponseDetails comprueba el JSON y los estados HTTP de error.
func TestResponseDetails(t *testing.T) {
	for _, code := range []int{200, 404, 500} { // Probamos éxito y errores del servidor.
		t.Run(http.StatusText(code), func(t *testing.T) { // Separamos los resultados por estado.
			const body = `{"message":"Hola"}`                                                            // Definimos el JSON esperado.
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Simulamos una API.
				w.Header().Set("Content-Type", "application/json") // Indicamos el formato.
				w.WriteHeader(code)                                // Enviamos el estado del caso.
				w.Write([]byte(body))                              // Devolvemos el JSON.
			}))
			defer server.Close()                                   // Apagamos el servidor.
			res, err := NewClient().Send(Request{URL: server.URL}) // Consultamos la API local.
			if err != nil {                                        // Un 404 o 500 sigue siendo una respuesta válida.
				t.Fatal(err) // Informamos del fallo de transporte.
			}
			if res.StatusCode != code || res.Status != strconv.Itoa(code)+" "+http.StatusText(code) { // Comparamos el estado completo.
				t.Errorf("Estado inesperado: %s", res.Status) // Mostramos el estado recibido.
			}
			if res.Protocol != "HTTP/1.1" || res.ContentType != "application/json" || string(res.Body) != body { // Revisamos los datos.
				t.Error("El protocolo, el formato o el JSON cambiaron") // Marcamos el fallo.
			}
		})
	}
}

// TestBodyLimit comprueba el límite con una respuesta de tamaño desconocido.
func TestBodyLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Enviamos cuatro bytes.
		w.(http.Flusher).Flush() // Enviamos las cabeceras antes de conocer el tamaño.
		w.Write([]byte("Hola"))  // Mandamos el cuerpo por separado.
	}))
	defer server.Close()                                      // Liberamos el servidor.
	req := Request{URL: server.URL}                           // Usamos el mismo destino en ambos casos.
	exact := NewClientWithConfig(Config{MaxResponseBytes: 4}) // Permitimos cuatro bytes.
	if _, err := exact.Send(req); err != nil {                // El límite exacto debe funcionar.
		t.Fatal(err) // Mostramos el error inesperado.
	}
	small := NewClientWithConfig(Config{MaxResponseBytes: 3})      // Permitimos solo tres bytes.
	res, err := small.Send(req)                                    // Intentamos leer cuatro bytes.
	var limit *http.MaxBytesError                                  // Buscamos el error de tamaño de Go.
	if res != nil || !errors.As(err, &limit) || limit.Limit != 3 { // Verificamos el rechazo completo.
		t.Errorf("Esperaba un error de tamaño y recibí %v", err) // Mostramos el fallo.
	}
}

// TestRedirects comprueba el historial, la desactivación y el máximo de saltos.
func TestRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Creamos una ruta con dos saltos.
		switch r.URL.Path { // Elegimos el destino según la ruta.
		case "/": // Primer salto.
			http.Redirect(w, r, "/middle", 302) // Redirigimos al punto intermedio.
		case "/middle": // Segundo salto.
			http.Redirect(w, r, "/end", 307) // Llegamos al destino final.
		default: // Fin de la cadena.
			w.WriteHeader(204) // Confirmamos la llegada.
		}
	}))
	defer server.Close()                                                // Cerramos el servidor.
	req := Request{URL: server.URL + "/"}                               // Empezamos en la raíz.
	client := NewClientWithConfig(Config{MaxRedirects: 2})              // Permitimos los dos saltos.
	res, err := client.Send(req)                                        // Seguimos la cadena.
	if err != nil || res.StatusCode != 204 || len(res.Redirects) != 2 { // Comprobamos el resultado final.
		t.Fatalf("Falló la cadena de dos saltos: %v", err) // Paramos si falta el historial.
	}
	first, last := res.Redirects[0], res.Redirects[1]                                                               // Consultamos los saltos en orden.
	if first.StatusCode != 302 || last.StatusCode != 307 || first.To != last.From || last.To != server.URL+"/end" { // Comparamos la ruta.
		t.Errorf("Historial inesperado: %v", res.Redirects) // Mostramos los saltos locales.
	}
	stopped := NewClientWithConfig(Config{DisableRedirects: true})      // Desactivamos el seguimiento.
	res, err = stopped.Send(req)                                        // Pedimos la primera respuesta.
	if err != nil || res.StatusCode != 302 || len(res.Redirects) != 0 { // Debemos quedarnos en la raíz.
		t.Error("Se siguió una redirección desactivada") // Indicamos el fallo.
	}
	limited := NewClientWithConfig(Config{MaxRedirects: 1}) // Permitimos un único salto.
	if _, err := limited.Send(req); err == nil {            // El segundo salto debe fallar.
		t.Error("Se superó el máximo de saltos") // Marcamos el exceso.
	}
}

// TestCookies comprueba que cada cliente tenga su propia sesión.
func TestCookies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Simulamos una sesión.
		if _, err := r.Cookie("session"); err == nil { // Reconocemos la cookie enviada por Moquis.
			w.WriteHeader(204) // Indicamos que la sesión continúa.
			return             // Terminamos la petición.
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "demo"}) // Iniciamos una sesión local.
	}))
	defer server.Close()                                        // Cerramos el servidor.
	enabled := NewClientWithConfig(Config{EnableCookies: true}) // Guardamos las cookies.
	disabled := NewClient()                                     // Usamos el comportamiento predeterminado.
	for _, client := range []*Client{enabled, disabled} {       // Probamos cada opción dos veces.
		for attempt := 1; attempt <= 2; attempt++ { // Repetimos la consulta.
			res, err := client.Send(Request{URL: server.URL}) // Enviamos la petición.
			if err != nil {                                   // Revisamos el envío.
				t.Fatal(err) // Informamos del error.
			}
			expected := 200                        // Cada sesión nueva comienza sin cookie.
			if client == enabled && attempt == 2 { // Solo este cliente debe recordar la sesión.
				expected = 204 // Esperamos la confirmación.
			}
			if res.StatusCode != expected { // Comparamos el estado.
				t.Errorf("Intento %d: esperaba %d y recibí %d", attempt, expected, res.StatusCode) // Indicamos el fallo.
			}
		}
	}
}

// TestCancelAndTimeout distingue la cancelación manual del tiempo agotado.
func TestCancelAndTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())                                               // Creamos una señal de cancelación.
	defer cancel()                                                                               // Liberamos el contexto al finalizar.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Simulamos una respuesta lenta.
		if r.URL.Path == "/cancel" { // Esperamos a que la petición llegue al servidor.
			cancel() // Cancelamos el envío en curso.
		}
		<-r.Context().Done() // Esperamos a que el cliente cierre la conexión.
	}))
	defer server.Close()                                                                                                 // Liberamos el servidor.
	client := NewClientWithConfig(Config{Timeout: 100 * time.Millisecond})                                               // Reducimos la espera automática.
	if _, err := NewClient().SendContext(ctx, Request{URL: server.URL + "/cancel"}); !errors.Is(err, context.Canceled) { // Identificamos la cancelación.
		t.Errorf("Esperaba cancelación y recibí %v", err) // Mostramos el motivo inesperado.
	}
	if _, err := client.Send(Request{URL: server.URL}); !errors.Is(err, context.DeadlineExceeded) { // Identificamos el timeout.
		t.Errorf("Esperaba tiempo agotado y recibí %v", err) // Mostramos el fallo.
	}
	server.Close()                                                   // Dejamos el puerto sin servidor.
	if _, err := client.Send(Request{URL: server.URL}); err == nil { // Intentamos conectar de nuevo.
		t.Error("Esperaba un error de conexión") // Marcamos el fallo.
	}
}

// TestSharedClient comprueba que dos envíos simultáneos conserven historiales separados.
func TestSharedClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // Recibimos ambas peticiones.
		if r.URL.Path == "/end" { // Detectamos el destino común.
			w.WriteHeader(http.StatusOK) // Terminamos la cadena de redirecciones.
			return                       // Evitamos otro salto.
		}
		http.Redirect(w, r, "/end", http.StatusFound) // Redirigimos cada origen una vez.
	}))
	t.Cleanup(server.Close)                                    // Esperamos a que terminen las dos pruebas antes de cerrar.
	client := NewClientWithConfig(Config{EnableCookies: true}) // Compartimos el mismo cliente.
	for _, path := range []string{"/one", "/two"} {            // Usamos dos orígenes distintos.
		t.Run(path, func(t *testing.T) { // Probamos cada origen.
			t.Parallel()                                  // Permitimos que los envíos coincidan.
			origin := server.URL + path                   // Guardamos el origen esperado.
			res, err := client.Send(Request{URL: origin}) // Seguimos el salto.
			if err != nil {                               // Comprobamos el envío.
				t.Fatal(err) // Mostramos el error.
			}
			if len(res.Redirects) != 1 || res.Redirects[0].From != origin { // Revisamos que el historial sea propio.
				t.Error("El historial no corresponde a esta petición") // Avisamos si se mezclaron los saltos.
			}
		})
	}
}
