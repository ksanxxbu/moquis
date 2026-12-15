# 5. ¿Cómo recuerda Moquis lo que hiciste ayer?

Cuando cierras la terminal, las variables de Go desaparecen. Para consultar una petición mañana, Moquis escribe un resumen en un archivo SQLite. SQLite organiza la información en tablas y funciona dentro del propio programa.

## Prueba desde tu terminal

```bash
# Consulta los últimos veinte envíos de esta cuenta.
moquis history
# Haz una consulta de ejemplo si tienes conexión a internet.
moquis get https://example.com -v
# Muestra solo el envío más reciente.
moquis history -n 1
# Omite el registro de esta petición.
moquis get https://example.com --no-history
```

Cada fila muestra la hora local, el método, el origen, el estado, la duración y los bytes. Para una URL como `https://example.com/users/7?page=2`, el origen es `https://example.com`. La ruta y los parámetros quedan fuera. También se omiten las cabeceras, los cuerpos y las credenciales de la URL. El nombre del servidor sí queda registrado. Si es privado, usa `--no-history`.

Una respuesta 404 aparece como 404. Un fallo de conexión con un origen válido aparece como ERROR. Si interrumpes el envío con Ctrl+C se omite el registro. Si falla SQLite, Moquis muestra un aviso y conserva el resultado del envío.

## Sigue una fila por el código

1. En [main.go](../apps/cli/main.go), el método `send` toma la hora de inicio y llama al motor.
2. En [history.go de la CLI](../apps/cli/history.go), `recordHistory` extrae los datos que se pueden recordar. El tipo [history.Entry](../core/history/history.go) es el molde de una fila.
3. En [el adaptador SQLite](../storage/sqlite/history.go), `Open` abre la base. La primera vez, `CREATE TABLE IF NOT EXISTS` crea la tabla. En usos posteriores conserva los registros.
4. `Record` inserta una fila. Cada signo de interrogación de la sentencia SQL recibe un valor por separado. Así los datos se tratan como datos incluso si contienen comillas.
5. `Recent` consulta las filas en orden descendente por fecha. El límite indica cuántas quieres leer. `rows.Next()` avanza una fila y `rows.Scan(&entry.Method, ...)` ilustra cómo Go escribe valores en campos mediante sus direcciones. En el archivo verás las direcciones en el orden exacto de las columnas.
6. `defer db.Close()` cierra la conexión al salir del comando. El archivo permanece en disco.

El paquete `database/sql` proporciona las operaciones y `modernc.org/sqlite` es el controlador que sabe manejar SQLite. El guion bajo en su import permite que Go ejecute el registro del controlador al iniciar el programa.

## Ubicación y borrado

En Linux, por defecto se usa `~/.config/moquis/history.db`. Si configuraste `XDG_CONFIG_HOME`, Go usa esa carpeta de configuración. También puedes indicar una carpeta propia con `MOQUIS_HOME`. Las pruebas usan esa variable con directorios temporales.

```bash
# Consulta un perfil aparte dentro de una carpeta temporal.
MOQUIS_HOME="$(mktemp -d)" moquis history
```

El historial se conserva hasta que lo borres. Para vaciar todas las filas del perfil actual usa `moquis history clear --yes`. Es una operación de borrado lógico de SQLite. Los archivos de las colecciones se administran aparte.

Continúa con [las colecciones y los entornos](06-colecciones.md).
