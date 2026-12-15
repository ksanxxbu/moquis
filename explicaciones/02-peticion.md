# 2. Cómo se construye una petición

Abre [prepare.go](../apps/cli/prepare.go). El método `prepare` toma las preferencias de la terminal y construye el mismo `request.Request` que utilizabas en las pruebas del motor.

```bash
# Envía dos cabeceras y dos parámetros con una sola petición.
moquis get 'https://example.com/users?page=1' -q page=2 -q 'name=José & Ana' -H 'Accept: application/json' -H 'X-Client: Moquis'
```

Las comillas hacen que la terminal entregue los espacios y el símbolo `&` como parte del mismo argumento. Esta dirección es un ejemplo para estudiar la petición. La respuesta depende de la API.

## Un parámetro paso a paso

1. Cobra recoge las dos apariciones de `-q` en un `[]string`. Esa lista contiene `page=2` y `name=José & Ana`.
2. `for _, pair := range o.query` recorre la lista. El guion bajo descarta la posición porque solo necesitamos el texto.
3. `strings.Cut(pair, "=")` devuelve tres cosas. Para `page=2` devuelve `"page"`, `"2"` y `true`. El último dato indica que encontró el separador. Si escribes `key=a=b`, conserva `a=b`.
4. `req.QueryParams[key] = value` guarda cada par en el mapa. Al repetir una clave gana el último valor.
5. El [motor](../core/request/client.go) combina estos cambios con los parámetros de la URL. Reemplaza la página 1 por la 2 y codifica el nombre como `Jos%C3%A9+%26+Ana`. Así el servidor puede distinguir el símbolo del nombre del separador entre parámetros.

## Cabeceras y cuerpo

Para las cabeceras usamos el primer separador `:`. Go normaliza nombres como `content-type` a `Content-Type`. Si repites una cabecera gana la última. El mapa se crea con `make` para poder guardar pares directamente.

```bash
# Envía texto que contiene JSON y especifica su tipo manualmente.
moquis patch https://example.com/users/1 -b '{"age":23}' -H 'Content-Type: application/merge-patch+json'
```

`json.Valid` comprueba si el contenido es JSON válido. Moquis propone `application/json` en ese caso. Después lee las cabeceras manuales, de modo que el ejemplo conserva el formato específico de PATCH. El texto ordinario también se puede enviar con `-b`.

## Bearer y Basic

Usa valores ficticios al practicar. Los argumentos pueden quedar en el historial de la terminal y ser visibles para otros procesos. Para datos reales utiliza HTTPS y ten presente esa limitación de la CLI.

```bash
# Prueba Bearer con un token ficticio.
moquis get https://example.com/profile --bearer demo
# Prueba Basic con un usuario ficticio y una contraseña que contiene dos puntos.
moquis get https://example.com/profile --basic 'ana:demo:123'
```

En la segunda línea el usuario es `ana` y la contraseña es `demo:123`. El primer separador divide las dos partes. Go prepara la cabecera Basic usando Base64, una codificación reversible.

Cobra impide combinar las dos opciones. La CLI asigna un valor `auth.Basic` o `auth.Bearer` al campo `Auth`. Ambos cumplen la interfaz `Authenticator` porque implementan `Apply`. El motor llama al método que corresponde. Si escribes también una cabecera Authorization, el método elegido tiene prioridad.

## Cookies y redirecciones

```bash
# Envía dos cookies iniciales y recuerda las que entregue el servidor durante los saltos.
moquis get https://example.com --cookie tema=oscuro --cookie idioma=es --cookies -v
# Inspecciona la primera respuesta, aunque el servidor sugiera otra dirección.
moquis get https://example.com --no-redirects -v
# Permite hasta tres saltos y un cuerpo de hasta 4096 bytes.
moquis get https://example.com --max-redirects 3 --max-bytes 4096 -v
```

`--cookie` añade un dato que ya conoces. `--cookies` activa el almacén en memoria del cliente. Por ejemplo, un servidor puede enviar una cookie de sesión junto con un estado 302. Al seguir la redirección, Go comprueba si puede enviar esa cookie al destino. Al salir del programa se pierde la sesión. Cada invocación crea un cliente nuevo.

Elige entre `--no-redirects` y `--max-redirects`. El primero detiene los saltos. El segundo permite seguirlos hasta el máximo indicado. Los límites de tamaño, tiempo y saltos deben ser positivos.

Sigue con [la presentación de la respuesta](03-respuesta.md).
