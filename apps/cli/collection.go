package main // Controlamos las peticiones guardadas desde la terminal.

import (
	"encoding/json" // Leemos y escribimos archivos versionables.
	"errors"        // Explicamos opciones incompatibles.
	"fmt"           // Mostramos los nombres de las peticiones.
	"os"            // Leemos las plantillas locales.
	"path/filepath" // Recorremos las carpetas.
	"strings"       // Normalizamos nombres de métodos y archivos.
	"time"          // Traducimos segundos de Desktop.

	"github.com/ksanxxbu/moquis/core/collection" // Resolvemos las variables de cada petición.
	"github.com/ksanxxbu/moquis/core/request"    // Reutilizamos el modelo del motor.
	"github.com/spf13/cobra"                     // Registramos los comandos nuevos.
)

// templatePath permite escribir el nombre con o sin extensión.
func templatePath(name string) string {
	if filepath.Ext(name) == ".json" { // Comprobamos la extensión.
		return name // Conservamos la ruta completa.
	}
	return name + ".json" // Añadimos la extensión habitual.
}

// savedCommand guarda una plantilla o ejecuta una existente.
func savedCommand(action string) *cobra.Command {
	var opt options                                                                                          // Recibimos los campos y opciones.
	var env string                                                                                           // Ruta al archivo de variables.
	cmd := &cobra.Command{Use: "run ARCHIVO", Short: "Ejecutar una petición JSON", Args: cobra.ExactArgs(1)} // Preparamos la ejecución individual.
	if action == "save" {                                                                                    // Guardamos sin enviar.
		cmd.Use = "save ARCHIVO MÉTODO URL"                                                      // Pedimos el destino y la petición.
		cmd.Short = "Guardar una petición JSON sin enviarla"                                     // Explicamos el efecto.
		cmd.Args = cobra.ExactArgs(3)                                                            // Exigimos los tres datos.
		cmd.Flags().StringArrayVarP(&opt.header, "header", "H", nil, "Cabecera de la plantilla") // Aceptamos cabeceras repetibles.
		cmd.Flags().StringArrayVarP(&opt.query, "query", "q", nil, "Parámetro de la plantilla")  // Aceptamos parámetros repetibles.
		cmd.Flags().StringVarP(&opt.body, "body", "b", "", "Cuerpo de la plantilla")             // Guardamos texto.
		cmd.RunE = func(cmd *cobra.Command, args []string) error {                               // Escribimos únicamente los campos indicados.
			item := collection.Template{Method: strings.ToUpper(args[1]), URL: args[2], Headers: opt.header, Query: opt.query, Body: opt.body} // Conservamos las variables literales.
			if !validMethod(item.Method) {                                                                                                     // Aceptamos los métodos disponibles en Moquis.
				return errors.New("usa GET, POST, PUT, PATCH o DELETE") // Indicamos las opciones válidas.
			}
			data, err := json.MarshalIndent(item, "", "  ") // Generamos JSON legible.
			if err != nil {                                 // Revisamos la conversión.
				return err // Comunicamos el fallo.
			}
			path := templatePath(args[0])                                 // Elegimos el nombre del archivo.
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { // Creamos la colección si hace falta.
				return err // Informamos de errores de permisos.
			}
			return saveFile(path, append(data, '\n')) // Protegemos cualquier archivo existente.
		}
		return cmd // Terminamos el registro de save.
	}
	opt.bind(cmd)                                                       // Permitimos las mismas opciones que en GET.
	cmd.Flags().StringVar(&env, "env", "", "Archivo JSON de variables") // Elegimos un entorno explícito.
	cmd.RunE = func(cmd *cobra.Command, args []string) error {          // Leemos una sola plantilla.
		return opt.runFiles(cmd, []string{templatePath(args[0])}, env) // Compartimos el recorrido con el lote.
	}
	return cmd // Entregamos run.
}

// validMethod limita los archivos al conjunto de comandos admitidos.
func validMethod(method string) bool {
	switch method { // Revisamos el método de la plantilla.
	case "GET", "POST", "PUT", "PATCH", "DELETE": // Métodos disponibles.
		return true // Aceptamos el método.
	}
	return false // Rechazamos nombres desconocidos.
}

// collectionCommand agrupa los archivos JSON de una carpeta en orden alfabético.
func collectionCommand() *cobra.Command {
	root := &cobra.Command{Use: "collection", Short: "Listar o ejecutar una carpeta de peticiones"} // Agrupamos las acciones.
	var env string                                                                                  // Seleccionamos el entorno del lote.
	var opt options                                                                                 // Compartimos opciones entre los envíos.
	for _, action := range []string{"list", "run"} {                                                // Ofrecemos inspección y ejecución.
		cmd := &cobra.Command{Use: action + " CARPETA", Args: cobra.ExactArgs(1)} // Recibimos una carpeta.
		if action == "run" {                                                      // Las opciones de envío solo tienen sentido al ejecutar.
			cmd.Short = "Ejecutar los JSON por orden de nombre"                 // Explicamos el orden.
			opt.bind(cmd)                                                       // Reutilizamos las opciones HTTP.
			cmd.Flags().StringVar(&env, "env", "", "Archivo JSON de variables") // Todas las plantillas comparten el entorno.
		} else {
			cmd.Short = "Listar los JSON sin enviar peticiones" // Mostramos el contenido sin conectarnos.
		}
		cmd.RunE = func(cmd *cobra.Command, args []string) error { // Obtenemos los archivos directamente de la carpeta.
			entries, err := os.ReadDir(args[0]) // Go los entrega ordenados por nombre.
			if err != nil {                     // Comprobamos el acceso.
				return err // Informamos de la ruta inválida.
			}
			var files []string              // Guardamos los nombres seleccionados.
			for _, entry := range entries { // Revisamos cada elemento.
				if entry.Type().IsRegular() && filepath.Ext(entry.Name()) == ".json" { // Excluimos carpetas y enlaces.
					files = append(files, filepath.Join(args[0], entry.Name())) // Conservamos la ruta.
				}
			}
			if action == "list" { // Solo mostramos el inventario.
				for _, path := range files { // Recorremos los archivos.
					fmt.Fprintln(cmd.OutOrStdout(), path) // Imprimimos una ruta por línea.
				}
				return nil // Terminamos sin enviar.
			}
			if len(files) == 0 || opt.output != "" { // Evitamos colecciones vacías y destinos de descarga compartidos.
				return errors.New("usa una carpeta con archivos JSON y reserva --output para peticiones individuales") // Explicamos los límites.
			}
			return opt.runFiles(cmd, files, env) // Ejecutamos el lote.
		}
		root.AddCommand(cmd) // Registramos la acción.
	}
	return root // Devolvemos el grupo de comandos.
}

// runFiles prepara todas las plantillas antes de iniciar el primer envío.
func (o options) runFiles(cmd *cobra.Command, files []string, env string) error {
	var values map[string]string // Los valores del entorno son cadenas.
	if env != "" {               // Cargamos solo el entorno elegido.
		data, err := os.ReadFile(templatePath(env)) // Leemos las variables.
		if err != nil {                             // Revisamos el acceso.
			return err // Indicamos qué archivo falta.
		}
		if err := json.Unmarshal(data, &values); err != nil { // Convertimos el objeto JSON a un mapa.
			return fmt.Errorf("entorno inválido: %w", err) // Mostramos el problema de formato.
		}
	}
	var configs []options          // Conservamos opciones por archivo.
	var requests []request.Request // Conservamos el orden de ejecución.
	for _, path := range files {   // Preparamos todas las peticiones.
		data, err := os.ReadFile(path) // Abrimos la plantilla.
		if err != nil {                // Comprobamos la lectura.
			return err // Detenemos el lote antes de enviar.
		}
		var item collection.Template                                                                       // Definimos el destino del JSON.
		if err := json.Unmarshal(data, &item); err != nil || !validMethod(item.Method) || item.URL == "" { // Revisamos los campos obligatorios.
			return fmt.Errorf("plantilla inválida en %s: revisa method y url", path) // Identificamos la plantilla.
		}
		if err := item.Resolve(values); err != nil { // Sustituimos las referencias declaradas.
			return fmt.Errorf("%s: %w", path, err) // Indicamos qué variable falta.
		}
		current := o // Separamos las opciones de cada petición.
		if item.Timeout > 0 && !cmd.Flags().Changed("timeout") {
			current.timeout = time.Duration(item.Timeout) * time.Second
		} // Priorizamos la terminal.
		if item.Max > 0 && !cmd.Flags().Changed("max-bytes") {
			current.maxBytes = int64(item.Max) << 20
		} // Traducimos MiB.
		if item.Hops > 0 && !cmd.Flags().Changed("max-redirects") {
			current.maxRedirects = item.Hops
		} // Aplicamos saltos.
		if !cmd.Flags().Changed("no-redirects") && !cmd.Flags().Changed("max-redirects") {
			current.noRedirects = item.Stop
		} // Conservamos el seguimiento.
		if !cmd.Flags().Changed("cookies") {
			current.cookies = item.Cookies
		} // Aplicamos cookies.
		if !cmd.Flags().Changed("no-history") {
			current.noHistory = item.Private
		} // Respetamos la privacidad.
		if current.basic == "" && current.bearer == "" {
			current.basic = item.Basic
		} // Aplicamos la referencia resuelta.
		configs = append(configs, current)                 // Asociamos las opciones con su petición.
		current.header = append(item.Headers, o.header...) // Las opciones manuales tienen prioridad.
		current.query = append(item.Query, o.query...)     // Combinamos los parámetros.
		if !cmd.Flags().Changed("body") {                  // Respetamos incluso un cuerpo manual vacío.
			current.body = item.Body // Tomamos el cuerpo de la plantilla.
		}
		req, err := current.prepare(item.Method, item.URL) // Reutilizamos las validaciones de la CLI.
		if err != nil {                                    // Revisamos el formato.
			return fmt.Errorf("%s: %w", path, err) // Identificamos la petición afectada.
		}
		requests = append(requests, req) // Guardamos la petición preparada.
	}
	for i, req := range requests { // Ejecutamos en orden.
		if len(files) > 1 { // Identificamos cada resultado del lote.
			fmt.Fprintln(cmd.ErrOrStderr(), files[i]) // Separamos el nombre del cuerpo.
		}
		if err := configs[i].send(cmd, req); err != nil { // Enviamos mediante el mismo motor.
			return fmt.Errorf("%s: %w", files[i], err) // Detenemos el lote en el primer fallo de ejecución.
		}
		if len(files) > 1 && !o.raw { // Facilitamos la lectura de respuestas consecutivas.
			fmt.Fprintln(cmd.OutOrStdout()) // Separamos los cuerpos con una línea.
		}
	}
	return nil // Terminamos el lote.
}
