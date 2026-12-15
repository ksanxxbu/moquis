package main // Historial de terminal.
import (
	"errors"                                    // Validamos opciones.
	"fmt"                                       // Mostramos datos.
	"github.com/ksanxxbu/moquis/services"       // Compartimos el historial.
	"github.com/ksanxxbu/moquis/storage/sqlite" // Consultamos entradas.
	"github.com/spf13/cobra"                    // Interpretamos argumentos.
	"strconv"                                   // Convertimos códigos.
	"text/tabwriter"                            // Alineamos filas.
	"time"                                      // Formateamos fechas.
)

// historyCommand lista el historial y permite borrarlo con confirmación explícita.
func historyCommand() *cobra.Command {
	var limit int          // Cantidad de entradas visibles.
	var yes bool           // Confirmación para vaciar el historial.
	cmd := &cobra.Command{ // Definimos la consulta principal.
		Use:   "history",                              // Nombre del comando.
		Short: "Ver el historial local de peticiones", // Descripción en la ayuda.
		Args:  cobra.NoArgs,                           // Evitamos argumentos inesperados.
		RunE: func(cmd *cobra.Command, args []string) error { // Consultamos las últimas peticiones.
			if limit < 1 { // Exigimos un límite positivo.
				return errors.New("--limit debe ser positivo") // Indicamos la corrección.
			}
			db, err := services.OpenHistory(cmd.Context()) // Abrimos la base del usuario.
			if err != nil {                                // Verificamos la conexión.
				return err // Comunicamos el error.
			}
			defer db.Close()                                        // Cerramos la conexión al terminar.
			entries, err := sqlite.Recent(cmd.Context(), db, limit) // Recuperamos el historial ordenado.
			if err != nil {                                         // Comprobamos la lectura.
				return err // Informamos del fallo.
			}
			if len(entries) == 0 { // Explicamos el primer uso.
				fmt.Fprintln(cmd.OutOrStdout(), "Historial vacío") // Mostramos un mensaje breve.
				return nil                                         // Terminamos la consulta.
			}
			table := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)          // Ajustamos las columnas a su contenido.
			fmt.Fprintln(table, "FECHA LOCAL\tMÉTODO\tORIGEN\tESTADO\tTIEMPO\tBYTES") // Mostramos los títulos.
			for _, entry := range entries {                                           // Mostramos un envío por línea.
				status := strconv.Itoa(entry.Status) // Convertimos el código a texto.
				if entry.Status == 0 {               // Identificamos intentos sin respuesta.
					status = "ERROR" // Distinguimos fallos de estados HTTP.
				}
				fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\t%d\n", entry.At.Format(time.DateTime), entry.Method, entry.Origin, status, entry.Duration, entry.Size) // Escribimos la fila.
			}
			return table.Flush() // Entregamos la tabla a la terminal.
		},
	}
	cmd.Flags().IntVarP(&limit, "limit", "n", 20, "Cantidad de envíos recientes") // Mostramos veinte por defecto.
	clearCmd := &cobra.Command{                                                   // Separamos el borrado de la consulta.
		Use: "clear", Short: "Vaciar el historial local", Args: cobra.NoArgs, // Definimos la acción.
		RunE: func(cmd *cobra.Command, args []string) error { // Borramos solo por petición explícita.
			if !yes { // Evitamos borrados accidentales.
				return errors.New("confirma con moquis history clear --yes") // Explicamos la confirmación.
			}
			db, err := services.OpenHistory(cmd.Context()) // Abrimos el historial.
			if err != nil {                                // Revisamos el acceso.
				return err // Informamos del fallo.
			}
			defer db.Close()                       // Liberamos SQLite.
			return sqlite.Clear(cmd.Context(), db) // Eliminamos solo las entradas del historial.
		},
	}
	clearCmd.Flags().BoolVar(&yes, "yes", false, "Confirmar el borrado del historial") // Registramos la confirmación.
	cmd.AddCommand(clearCmd)                                                           // Añadimos el subcomando.
	return cmd                                                                         // Entregamos el comando completo.
}
