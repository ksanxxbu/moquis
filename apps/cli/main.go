package main // Go inicia el programa de terminal en este paquete.

import (
	"context"                             // Permite cancelar una petición.
	"fmt"                                 // Escribe los resultados y errores.
	"github.com/ksanxxbu/moquis/services" // Compartimos el registro de actividad.
	"os"                                  // Permite devolver un código de salida.
	"os/signal"                           // Detecta Ctrl+C.
	"strings"                             // Convierte los métodos a minúsculas.
	"time"                                // Representa el tiempo de espera.

	"github.com/ksanxxbu/moquis/core/request" // Reutiliza el motor HTTP de Moquis.
	"github.com/spf13/cobra"                  // Interpreta los comandos y sus opciones.
)

func main() { // Inicia la CLI.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt) // Ctrl+C cancela el envío.
	err := newCommand().ExecuteContext(ctx)                               // Cobra lee los argumentos de la terminal.
	stop()                                                                // Dejamos de escuchar interrupciones.
	if err != nil {                                                       // Informamos de errores de uso o del motor.
		fmt.Fprintln(os.Stderr, "Error:", err) // Separamos el error del cuerpo de la respuesta.
		os.Exit(1)                             // Indicamos a la terminal que el comando falló.
	}
}

// newCommand reúne los cinco métodos bajo el comando moquis.
func newCommand() *cobra.Command {
	root := &cobra.Command{ // Define la ayuda general.
		Use:           "moquis",                 // Nombre del programa.
		Short:         "Cliente HTTP de Moquis", // Descripción visible en la ayuda.
		Version:       version,                  // Permite consultar la versión con --version.
		SilenceUsage:  true,                     // Evita repetir la ayuda ante errores de red.
		SilenceErrors: true,                     // main muestra cada error una sola vez.
	}
	root.AddCommand(savedCommand("save"), savedCommand("run"), collectionCommand()) // Gestionamos peticiones JSON.
	root.AddCommand(historyCommand())                                               // Permite consultar los envíos anteriores.
	root.AddCommand(&cobra.Command{                                                 // Añade la consulta de versión.
		Use:   "version",                      // Nombre del comando.
		Short: "Mostrar la versión de Moquis", // Descripción para la ayuda.
		Args:  cobra.NoArgs,                   // Evita argumentos adicionales.
		Run: func(cmd *cobra.Command, args []string) { // Responde sin conectar a internet.
			fmt.Fprintln(cmd.OutOrStdout(), "moquis version", version) // Muestra la versión compilada.
		},
	})
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} { // Recorremos los métodos disponibles.
		root.AddCommand(methodCommand(method)) // Añadimos un comando por método.
	}
	return root // Entregamos el programa listo para ejecutarse.
}

var version = "dev" // Se puede definir al compilar con -ldflags.

// options guarda las preferencias de una sola ejecución.
type options struct {
	noHistory    bool          // Omite el registro de este envío.
	body         string        // Contenido de la petición.
	timeout      time.Duration // Tiempo máximo, por ejemplo 5s.
	verbose      bool          // Mostrar estado, saltos, tipo, tamaño y tiempo.
	header       []string      // Cabecera repetible en formato Nombre: valor.
	query        []string      // Parámetro repetible en formato clave=valor.
	bearer       string        // Token de acceso sin prefijo.
	basic        string        // Credenciales usuario:contraseña.
	cookies      bool          // Recordar cookies durante las redirecciones.
	cookie       []string      // Cookie inicial nombre=valor, repetible.
	noRedirects  bool          // Devolver la primera redirección.
	maxRedirects int           // Máximo de saltos permitidos.
	maxBytes     int64         // Tamaño máximo de la respuesta en bytes.
	output       string        // Guardar el cuerpo en un archivo nuevo.
	pretty       bool          // Indentar JSON incluso en archivos o tuberías.
	raw          bool          // Conservar exactamente los bytes originales.
	noColor      bool          // Desactivar colores.
}

// methodCommand comparte las mismas opciones entre los métodos HTTP.
func methodCommand(method string) *cobra.Command {
	var opt options        // Cobra rellenará estos campos antes de enviar la petición.
	cmd := &cobra.Command{ // Describe el método.
		Use:   strings.ToLower(method) + " URL", // Esperamos una URL.
		Short: "Enviar una petición " + method,  // Describe la acción.
		Args:  cobra.ExactArgs(1),               // Validamos el número de argumentos.
		RunE: func(cmd *cobra.Command, args []string) error { // Ejecutamos las opciones elegidas.
			req, err := opt.prepare(method, args[0]) // Construimos la petición.
			if err != nil {                          // Validamos antes de abrir una conexión.
				return err // Explicamos qué opción corregir.
			}
			return opt.send(cmd, req) // Compartimos el envío con las colecciones.
		},
	}
	opt.bind(cmd) // Registramos las opciones de envío.
	return cmd    // Registramos el comando preparado.
}

// bind registra las opciones comunes a las peticiones individuales y guardadas.
func (opt *options) bind(cmd *cobra.Command) {
	flags := cmd.Flags()                                                                                  // Agrupamos las opciones del método.
	flags.BoolVar(&opt.noHistory, "no-history", false, "Omitir este envío del historial local")           // Permite una petición privada.
	flags.StringVarP(&opt.body, "body", "b", "", "Contenido de la petición")                              // Contenido de la petición.
	flags.DurationVarP(&opt.timeout, "timeout", "t", 30*time.Second, "Tiempo máximo, por ejemplo 5s")     // Tiempo máximo, por ejemplo 5s.
	flags.BoolVarP(&opt.verbose, "verbose", "v", false, "Mostrar estado, saltos, tipo, tamaño y tiempo")  // Mostrar estado, saltos, tipo, tamaño y tiempo.
	flags.StringArrayVarP(&opt.header, "header", "H", nil, "Cabecera repetible en formato Nombre: valor") // Cabecera repetible en formato Nombre: valor.
	flags.StringArrayVarP(&opt.query, "query", "q", nil, "Parámetro repetible en formato clave=valor")    // Parámetro repetible en formato clave=valor.
	flags.StringVar(&opt.bearer, "bearer", "", "Token de acceso sin prefijo")                             // Token de acceso sin prefijo.
	flags.StringVar(&opt.basic, "basic", "", "Credenciales usuario:contraseña")                           // Credenciales usuario:contraseña.
	flags.BoolVar(&opt.cookies, "cookies", false, "Recordar cookies durante las redirecciones")           // Recordar cookies durante las redirecciones.
	flags.StringArrayVar(&opt.cookie, "cookie", nil, "Cookie inicial nombre=valor, repetible")            // Cookie inicial nombre=valor, repetible.
	flags.BoolVar(&opt.noRedirects, "no-redirects", false, "Devolver la primera redirección")             // Devolver la primera redirección.
	flags.IntVar(&opt.maxRedirects, "max-redirects", 10, "Máximo de saltos permitidos")                   // Máximo de saltos permitidos.
	flags.Int64Var(&opt.maxBytes, "max-bytes", 10*1024*1024, "Tamaño máximo de la respuesta en bytes")    // Tamaño máximo de la respuesta en bytes.
	flags.StringVarP(&opt.output, "output", "o", "", "Guardar el cuerpo en un archivo nuevo")             // Guardar el cuerpo en un archivo nuevo.
	flags.BoolVar(&opt.pretty, "pretty", false, "Indentar JSON incluso en archivos o tuberías")           // Indentar JSON incluso en archivos o tuberías.
	flags.BoolVar(&opt.raw, "raw", false, "Conservar exactamente los bytes originales")                   // Conservar exactamente los bytes originales.
	flags.BoolVar(&opt.noColor, "no-color", false, "Desactivar colores")                                  // Desactivar colores.
	cmd.MarkFlagsMutuallyExclusive("bearer", "basic")                                                     // Evitamos dos autenticaciones simultáneas.
	cmd.MarkFlagsMutuallyExclusive("pretty", "raw")                                                       // Cada salida usa un formato.
	cmd.MarkFlagsMutuallyExclusive("no-redirects", "max-redirects")                                       // Evitamos reglas contradictorias.
}

// send ejecuta la petición ya preparada y actualiza el historial.
func (opt options) send(cmd *cobra.Command, req request.Request) error {
	config := request.Config{ // Trasladamos los límites al motor.
		Timeout:          opt.timeout,      // Limitamos la espera.
		MaxResponseBytes: opt.maxBytes,     // Limitamos la memoria dedicada al cuerpo.
		MaxRedirects:     opt.maxRedirects, // Limitamos los saltos.
		DisableRedirects: opt.noRedirects,  // Permitimos inspeccionar la primera redirección.
		EnableCookies:    opt.cookies,      // Guardamos cookies durante esta ejecución.
	}
	client := request.NewClientWithConfig(config)      // Creamos el cliente.
	start := time.Now()                                // Recordamos el inicio incluso si el envío falla.
	res, err := client.SendContext(cmd.Context(), req) // Conservamos la cancelación con Ctrl+C.
	if !opt.noHistory && cmd.Context().Err() == nil {  // Respetamos la privacidad y la cancelación.
		if saveErr := services.RecordHistory(cmd.Context(), req, res, start); saveErr != nil { // Revisamos el guardado por separado.
			fmt.Fprintln(cmd.ErrOrStderr(), "Aviso: historial no guardado:", saveErr) // Conservamos la respuesta HTTP.
		}
	}
	if err != nil { // Revisamos el resultado del envío.
		return err // Propagamos el fallo.
	}
	return opt.display(cmd, res) // Presentamos la respuesta.
}
