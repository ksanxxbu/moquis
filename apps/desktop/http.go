package main // Adaptador HTTP para la ventana.

import (
	"context"         // Cancelación por pestaña.
	"encoding/base64" // Previsualizamos imágenes.
	"errors"          // Identificamos fallos.
	"net/http"        // Reconocemos respuestas grandes.
	"net/url"         // Preparamos la dirección visible.
	"os"              // Descargamos bytes originales.
	"strings"         // Detectamos tipos de imagen.
	"time"            // Medimos duración.
	"unicode/utf8"    // Detectamos texto.

	"github.com/ksanxxbu/moquis/core/collection" // Resolvemos plantillas.
	"github.com/ksanxxbu/moquis/core/request"    // Enviamos por Go.
	"github.com/ksanxxbu/moquis/services"        // Compartimos validación e historial.
	"github.com/ksanxxbu/moquis/storage/sqlite"  // Consultamos actividad.
	"github.com/wailsapp/wails/v2/pkg/runtime"   // Elegimos archivos nativos.
)

type Input struct { // Datos de una operación.
	Basic    string              // Credenciales básicas solo en memoria.
	ID       string              // Identificador único.
	Tab      string              // Sesión de pestaña.
	Template collection.Template // Plantilla sin resolver.
	Values   map[string]string   // Entorno temporal.
	Timeout  int                 // Segundos.
	Max      int                 // MiB.
	Hops     int                 // Saltos.
	Stop     bool                // Detener redirecciones.
	Cookies  bool                // Habilitar sesión.
	Private  bool                // Omitir historial.
}

func (in Input) prepare() (request.Request, error) { // Validamos y resolvemos con el motor compartido.
	t := in.Template // Tomamos la plantilla de esta llamada.
	if err := t.Resolve(in.Values); err != nil {
		return request.Request{}, err
	} // Revisamos variables.
	if t.Basic != "" {
		in.Basic = t.Basic
	} // Usamos las referencias resueltas por Go.
	data := services.Input{Basic: in.Basic, Header: t.Headers, Query: t.Query, Body: t.Body} // Reutilizamos el mismo formato que la CLI.
	return data.Prepare(t.Method, t.URL)                                                     // Normalizamos cabeceras y parámetros.
}
func (a *App) Preview(in Input) (string, error) { // Calculamos la URL efectiva.
	req, err := in.prepare() // Resolvemos los campos.
	if err != nil {
		return "", err
	} // Informamos de variables ausentes.
	u, err := url.Parse(req.URL) // Interpretamos la dirección.
	if err != nil {
		return "", errors.New("URL")
	} // Omitimos datos sensibles del mensaje.
	if len(req.QueryParams) > 0 { // Combinamos los parámetros adicionales.
		q := u.Query() // Leemos la consulta actual.
		for k, v := range req.QueryParams {
			q.Set(k, v)
		} // Respetamos la última fila.
		u.RawQuery = q.Encode() // Escapamos los valores.
	}
	return u.Redacted(), nil // Ocultamos contraseñas.
}
func (a *App) Send(in Input) (map[string]any, error) { // Procesamos una petición por identificador.
	req, err := in.prepare() // Validamos la plantilla.
	if err != nil {
		return nil, err
	} // Devolvemos errores de preparación.
	if in.Timeout < 1 || in.Timeout > 86400 || in.Max < 1 || in.Max > 256 || in.Hops < 1 || in.Hops > 100 {
		return nil, errors.New("LIMITS")
	} // Acotamos recursos.
	cfg := request.Config{Timeout: time.Duration(in.Timeout) * time.Second, MaxResponseBytes: int64(in.Max) << 20, MaxRedirects: in.Hops, DisableRedirects: in.Stop, EnableCookies: in.Cookies} // Convertimos las unidades.
	ctx, cancel := context.WithCancel(a.ctx)                                                                                                                                                    // Creamos la señal independiente.
	defer cancel()                                                                                                                                                                              // Liberamos recursos al terminar.
	a.mu.Lock()                                                                                                                                                                                 // Buscamos la sesión sin carreras.
	if a.active[in.ID] != nil {
		a.mu.Unlock()
		return nil, errors.New("BUSY")
	} // Evitamos identificadores duplicados.
	a.active[in.ID] = cancel                       // Permitimos cancelar este envío.
	client := a.clients[in.Tab]                    // Consultamos las cookies de esta pestaña.
	if client == nil || a.configs[in.Tab] != cfg { // Cambiar opciones inicia una sesión limpia.
		client = request.NewClientWithConfig(cfg) // Aplicamos los límites.
		a.clients[in.Tab] = client                // Reutilizamos el cliente.
		a.configs[in.Tab] = cfg                   // Recordamos las opciones.
	}
	a.mu.Unlock()                                                          // Permitimos otros envíos durante la espera.
	defer func() { a.mu.Lock(); delete(a.active, in.ID); a.mu.Unlock() }() // Retiramos la operación terminada.
	start := time.Now()                                                    // Medimos errores de conexión.
	res, err := client.SendContext(ctx, req)                               // Ejecutamos la petición real.
	warning := false                                                       // Detectamos problemas de almacenamiento.
	if !in.Private && ctx.Err() == nil {
		warning = services.RecordHistory(ctx, req, res, start) != nil
	} // Compartimos la base con la CLI.
	if err != nil { // Traducimos errores sin revelar URLs.
		var large *http.MaxBytesError // Reconocemos el límite de tamaño.
		if errors.Is(err, context.Canceled) {
			return nil, errors.New("CANCEL")
		} // Cancelación manual.
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errors.New("TIMEOUT")
		} // Espera agotada.
		if errors.As(err, &large) {
			return nil, errors.New("SIZE")
		} // Respuesta demasiado grande.
		if strings.Contains(err.Error(), "redirecciones") {
			return nil, errors.New("REDIRECT")
		} // Saltos agotados.
		if _, e := url.ParseRequestURI(req.URL); e != nil || !strings.HasPrefix(req.URL, "http") {
			return nil, errors.New("URL")
		} // Dirección incorrecta.
		return nil, errors.New("NETWORK") // Evitamos imprimir secretos de transporte.
	}
	a.mu.Lock()                                  // Conservamos los bytes originales.
	a.bodies[in.ID] = res.Body                   // Permitimos guardarlos más tarde.
	a.mu.Unlock()                                // Desbloqueamos el adaptador.
	data := res.Body[:min(len(res.Body), 1<<20)] // Mostramos hasta un MiB.
	kind := "text"                               // Vista inicial.
	preview := string(data)                      // Extraemos el texto.
	if !utf8.Valid(res.Body) {
		kind = "binary"
		preview = ""
	} // Evitamos enviar binarios como texto.
	mime := http.DetectContentType(res.Body)                                 // Identificamos imágenes por su contenido.
	if mime == "image/png" || mime == "image/jpeg" || mime == "image/webp" { // Permitimos formatos de imagen pasivos.
		kind = "image" // Indicamos la vista previa.
		if len(data) == len(res.Body) {
			preview = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
		} // Codificamos imágenes pequeñas.
	}
	return map[string]any{"status": res.Status, "code": res.StatusCode, "protocol": res.Protocol, "type": res.ContentType, "headers": res.Headers, "ms": res.Duration.Milliseconds(), "size": res.Size, "redirects": res.Redirects, "body": preview, "kind": kind, "partial": len(data) < len(res.Body), "warning": warning}, nil // Entregamos la vista.
}
func (a *App) Cancel(id string) { // Interrumpimos solo la operación elegida.
	a.mu.Lock()
	defer a.mu.Unlock() // Protegemos el mapa.
	if cancel := a.active[id]; cancel != nil {
		cancel()
	} // Enviamos la señal.
}
func (a *App) ClearCookies(tab string) { // Eliminamos la sesión.
	a.mu.Lock()
	defer a.mu.Unlock() // Protegemos el mapa.
	delete(a.clients, tab)
	delete(a.configs, tab) // Retiramos opciones y cookies.
}
func (a *App) Release(id string) { // Liberamos una respuesta.
	a.mu.Lock()
	defer a.mu.Unlock()  // Sincronizamos el acceso.
	delete(a.bodies, id) // Permitimos recuperar memoria.
}
func (a *App) Body(id string) string { // Recuperamos el texto completo.
	a.mu.Lock()
	defer a.mu.Unlock()         // Protegemos el contenido.
	return string(a.bodies[id]) // Convertimos a texto bajo demanda.
}
func (a *App) Download(id string) error { // Guardamos la respuesta original.
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{DefaultFilename: "response.bin"}) // Elegimos destino.
	if err != nil || path == "" {
		return err
	} // Respetamos cancelar.
	a.mu.Lock()
	body, ok := a.bodies[id]
	a.mu.Unlock() // Recuperamos el contenido.
	if !ok {
		return errors.New("MISSING")
	} // Comprobamos su disponibilidad.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600) // Protegemos archivos existentes.
	if err != nil {
		return err
	} // Mostramos el fallo.
	_, err = f.Write(body)            // Conservamos los bytes originales.
	err = errors.Join(err, f.Close()) // Comprobamos el cierre.
	if err != nil {
		os.Remove(path)
	} // Quitamos la descarga parcial.
	return err // Comunicamos el resultado.
}
func (a *App) History(search string, limit int) ([]map[string]any, error) { // Filtramos actividad.
	db, err := services.OpenHistory(a.ctx) // Abrimos la base compartida.
	if err != nil {
		return nil, err
	} // Avisamos si no está disponible.
	defer db.Close()                               // Liberamos SQLite.
	return sqlite.Search(a.ctx, db, search, limit) // Devolvemos registros.
}
func (a *App) DeleteHistory(id int64) error { // Borramos una fila o todo con confirmación en la UI.
	db, err := services.OpenHistory(a.ctx) // Abrimos SQLite.
	if err != nil {
		return err
	} // Comunicamos errores.
	defer db.Close() // Liberamos la conexión.
	if id == 0 {
		return sqlite.Clear(a.ctx, db)
	} // Vaciamos la tabla.
	_, err = db.ExecContext(a.ctx, "DELETE FROM history WHERE id=?", id) // Eliminamos solo la fila solicitada.
	return err                                                           // Confirmamos el resultado.
}
