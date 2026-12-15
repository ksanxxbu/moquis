package main // Presentamos el resultado en la terminal o en un archivo.

import (
	"bytes"         // Guardamos el JSON con sangría.
	"encoding/json" // Formateamos sin cambiar la precisión de los números.
	"fmt"           // Mostramos los detalles HTTP.
	"io"            // Admitimos terminales y tuberías.
	"os"            // Trabajamos con archivos y preferencias del entorno.

	"github.com/ksanxxbu/moquis/core/response" // Recibimos los datos del motor.
	"github.com/spf13/cobra"                   // Consultamos las salidas de la CLI.
	"golang.org/x/term"                        // Detectamos cuándo hay una terminal interactiva.
)

// terminal identifica si una persona está viendo directamente esta salida.
func terminal(out io.Writer) bool {
	file, ok := out.(*os.File)                   // Comprobamos si la salida tiene un descriptor.
	return ok && term.IsTerminal(int(file.Fd())) // Detectamos una terminal real.
}

// display separa los detalles del cuerpo de la respuesta.
func (o options) display(cmd *cobra.Command, res *response.Response) error {
	details := cmd.ErrOrStderr() // Usamos la salida de diagnóstico.
	if o.verbose {               // Incluimos el resumen solicitado.
		status := res.Status                                                                               // Empezamos con texto sencillo.
		if terminal(details) && !o.noColor && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" { // Respetamos las preferencias de color.
			color := "32"              // Verde para respuestas correctas.
			if res.StatusCode >= 400 { // Destacamos los errores HTTP.
				color = "31" // Rojo para errores.
			} else if res.StatusCode >= 300 { // Identificamos redirecciones.
				color = "33" // Amarillo para redirecciones.
			}
			status = "\033[" + color + "m" + status + "\033[0m" // Coloreamos únicamente el estado.
		}
		fmt.Fprintln(details, res.Protocol, status) // Mostramos la versión HTTP y el resultado.
		for _, hop := range res.Redirects {         // Recorremos los saltos en orden.
			fmt.Fprintf(details, "  %d  %s → %s\n", hop.StatusCode, hop.From, hop.To) // Mostramos origen y destino.
		}
		fmt.Fprintf(details, "Tipo: %s\nTamaño: %d bytes\nTiempo: %s\n", res.ContentType, res.Size, res.Duration) // Resumimos el cuerpo.
	}
	out := cmd.OutOrStdout()                       // Elegimos la salida normal.
	data := res.Body                               // Conservamos los bytes originales por defecto.
	interactive := o.output == "" && terminal(out) // Detectamos lectura directa en pantalla.
	if o.pretty || (interactive && !o.raw) {       // Aplicamos sangría automática o solicitada.
		var formatted bytes.Buffer                                           // Construimos una copia legible.
		if json.Indent(&formatted, bytes.TrimSpace(data), "", "  ") == nil { // Solo cambiamos JSON válido.
			data = append(formatted.Bytes(), '\n') // Terminamos el documento en una línea propia.
		}
	}
	if o.output != "" { // Guardamos en disco si se indicó un destino.
		return saveFile(o.output, data) // Mantenemos limpia la terminal.
	}
	_, err := out.Write(data) // Escribimos el cuerpo.
	return err                // Propagamos los errores de escritura.
}

// saveFile crea un archivo privado sin reemplazar contenido previo.
func saveFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600) // Exigimos un nombre libre.
	if err != nil {                                                         // Detectamos rutas ocupadas o sin permisos.
		return err // Informamos del problema.
	}
	_, writeErr := file.Write(data)         // Escribimos los bytes elegidos.
	closeErr := file.Close()                // Comprobamos también el cierre del archivo.
	if writeErr != nil || closeErr != nil { // Evitamos dejar una descarga parcial.
		os.Remove(path)      // Retiramos el archivo incompleto.
		if writeErr != nil { // Priorizamos el primer error.
			return writeErr // Mostramos el fallo de escritura.
		}
	}
	return closeErr // Devolvemos el resultado del cierre.
}
