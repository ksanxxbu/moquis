# 3. De la respuesta a la pantalla

Abre [output.go](../apps/cli/output.go). El motor ya recibió los datos. El método `display` decide qué debe ir a la pantalla y qué debe conservarse como archivo.

## Dos salidas

Una aplicación de terminal puede escribir por dos canales a la vez. La terminal suele mostrar ambos en la misma ventana.

| Canal | Contenido | Función de Cobra |
|---|---|---|
| Salida estándar, stdout | Cuerpo de la respuesta | `cmd.OutOrStdout()` |
| Salida de diagnóstico, stderr | Errores y detalles de `-v` | `cmd.ErrOrStderr()` |

```bash
# Guarda el artículo en un archivo nuevo y muestra los detalles HTTP en pantalla.
moquis get https://jsonplaceholder.typicode.com/posts/1 -v -o articulo.json
```

Con `-v` verás el protocolo, el estado, los saltos seguidos, el tipo, el tamaño y la duración. El tamaño cuenta los bytes que leyó el motor antes de añadir sangría. Si compartes la salida detallada, revisa las URLs del historial porque pueden contener parámetros privados.

## ¿Cómo sabe Go si estás leyendo en pantalla?

La función `terminal` comprueba si el destino es un archivo del sistema con un descriptor conectado a una terminal. La biblioteca `golang.org/x/term` hace esa última comprobación. Moquis verifica por separado los dos canales.

El estado HTTP se colorea al usar `-v` en una terminal compatible. El color verde indica éxito, amarillo indica redirección y rojo indica un estado de error. Usa `--no-color` para una ejecución o define la variable de entorno `NO_COLOR=1` para desactivarlo.

## JSON y archivos

```bash
# Muestra JSON con sangría automática en pantalla.
moquis get https://jsonplaceholder.typicode.com/posts/1
# Conserva la respuesta tal como la entregó el motor.
moquis get https://jsonplaceholder.typicode.com/posts/1 --raw
# Guarda una copia legible con dos espacios de sangría.
moquis get https://jsonplaceholder.typicode.com/posts/1 --pretty -o articulo-legible.json
```

En una terminal, `json.Indent` intenta organizar el JSON con dos espacios por nivel. Por ejemplo, el contenido compacto `{"usuario":{"id":123}}` queda así.

```json
{
  "usuario": {
    "id": 123
  }
}
```

Esta función conserva los dígitos de los números grandes. Si el contenido es texto normal o datos binarios, se conservan los bytes. Los archivos y tuberías conservan el cuerpo original por defecto. Puedes forzar la sangría con `--pretty`. Cobra rechaza combinarlo con `--raw`.

`saveFile` crea el archivo con permisos de lectura y escritura para el propietario. La opción de Go `O_EXCL` evita reemplazar un archivo existente. Si falla la escritura, Moquis intenta retirar el archivo incompleto. El archivo se crea después de recibir la respuesta. Si una descarga de POST falla por una ruta ocupada, comprueba primero si el servidor ya aplicó el cambio.

## ¿Qué significa un error?

Un 404 significa que el servidor contestó. Moquis entrega su cuerpo y puedes consultar su estado con `-v`. Un fallo de conexión, un tiempo agotado o un límite de bytes excedido producen un error de ejecución y el programa termina con código 1.

Sigue con [las pruebas y la instalación](04-pruebas.md).
