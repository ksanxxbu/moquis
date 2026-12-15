# 4. Cómo probar, compilar e instalar

## El comando disponible en tu cuenta

```bash
# Pregunta a la terminal dónde encontró el programa.
command -v moquis
# Consulta la versión de desarrollo desde cualquier carpeta.
moquis version
```

En esta máquina, `~/.local/bin/moquis` es un enlace simbólico al ejecutable `bin/moquis` del proyecto. Un enlace guarda la ruta del archivo real. La terminal busca programas en los directorios de la variable `PATH`, que ya incluye `~/.local/bin` en tu cuenta.

Puedes ejecutar Moquis desde cualquier carpeta. Si mueves el proyecto tendrás que actualizar el enlace. En una instalación nueva con esa carpeta en el PATH y sin un comando anterior, puedes crear el enlace desde la raíz del repositorio después de compilar.

```bash
# Crea la carpeta personal de programas si hace falta.
mkdir -p "$HOME/.local/bin"
# Crea el enlace a este proyecto una sola vez.
ln -s "$PWD/bin/moquis" "$HOME/.local/bin/moquis"
```

## Después de cambiar el código

Ejecuta estos comandos desde la raíz del proyecto.

```bash
# Ejecuta las pruebas de terminal y muestra cada caso.
go test -count=1 -v ./apps/cli
# Repite todas las pruebas con el detector de accesos simultáneos incompatibles.
go test -race ./...
# Revisa posibles errores mediante análisis estático.
go vet ./...
# Actualiza el ejecutable al que apunta el enlace personal.
go build -o bin/moquis ./apps/cli
```

`go run ./apps/cli version` ejecuta el código actual en una compilación temporal. `moquis version` consulta el ejecutable que compilaste la última vez. Si los resultados difieren, vuelve a ejecutar el comando de compilación.

La variable `version` empieza con el texto `dev`. Cuando quieras probar una etiqueta, puedes cambiar solo el binario de prueba con el enlazador de Go.

```bash
# Genera un ejecutable separado con una etiqueta de ejemplo.
go build -ldflags="-X main.version=prueba" -o bin/moquis-prueba ./apps/cli
# Comprueba que el binario de prueba muestra su propia etiqueta.
./bin/moquis-prueba version
```

## Cómo leer las pruebas

Abre [main_test.go](../apps/cli/main_test.go) para ver los cinco métodos y [options_test.go](../apps/cli/options_test.go) para seguir las opciones nuevas.

1. `httptest.NewServer` crea una API temporal en tu computadora.
2. `cmd.SetArgs` simula lo que escribes después de la palabra moquis.
3. `cmd.SetOut` dirige la respuesta a un `bytes.Buffer`. Imagina una libreta en memoria donde la prueba puede leer lo que habría aparecido en pantalla.
4. `cmd.Execute()` recorre Cobra, la preparación, el motor HTTP y la salida.
5. El servidor revisa la petición y la prueba comprueba los resultados. Si algo cambia, `t.Error` marca el caso como fallido y `t.Fatal` además detiene ese caso.

En `TestOptions` la primera ruta entrega una cookie y redirige a otra. La segunda ruta comprueba si recibió esa cookie. Después se verifica que el JSON mantiene un número grande y que una segunda descarga no sobrescribe la primera. Los datos son ficticios.

```bash
# Ejecuta únicamente esa prueba para estudiarla paso a paso.
go test -count=1 -v ./apps/cli -run '^TestOptions$'
```

Puedes volver al [índice de la CLI](README.md).
