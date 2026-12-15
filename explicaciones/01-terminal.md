# 1. De la terminal a Go

Abre [main.go](../apps/cli/main.go). Empieza por la función `main()`. Go la ejecuta cuando arrancas el programa.

Imagina que escribes lo siguiente.

```bash
# Pide un usuario con un tiempo máximo de cinco segundos.
moquis get https://example.com/users/1 --timeout 5s -v
```

La terminal separa lo que escribiste en palabras. Cobra es la biblioteca que averigua la función de cada palabra.

| Texto | Cómo lo interpreta Moquis |
|---|---|
| `moquis` | Ejecutable que arranca la terminal |
| `get` | Comando que selecciona el método GET |
| `https://example.com/users/1` | Primer argumento, disponible en `args[0]` |
| `--timeout 5s` | Duración de cinco segundos |
| `-v` | Abreviatura de `--verbose`, activa un valor booleano |

## Cómo encuentra Go el comando

1. `newCommand()` crea el comando principal. Registra `version` y recorre los cinco métodos con un bucle.
2. `methodCommand(method)` crea una versión del comando para cada método. Cada una tiene su propia variable `opt`.
3. `ExecuteContext(ctx)` lee lo que escribiste. Cobra comprueba que haya exactamente una URL y que las opciones sean compatibles.
4. `RunE` es la función que Cobra llama cuando ya entendió los argumentos. La E recuerda que puede devolver un error. Si todo sale bien devuelve `nil`.

## ¿Dónde quedan las opciones?

`options` es un struct. Puedes imaginar una ficha con casillas para el cuerpo, el tiempo, la ruta de salida y las demás preferencias. `var opt options` crea una ficha para el comando.

Busca esta línea en el archivo.

```go
flags.DurationVarP(&opt.timeout, "timeout", "t", 30*time.Second, "Tiempo máximo, por ejemplo 5s") // Conecta la opción de la terminal con el campo timeout.
```

- `Duration` indica que Cobra debe entender unidades como `ms`, `s` y `m`.
- `&opt.timeout` le da la dirección del campo. Así Cobra puede escribir ahí el valor que eliges. Es el mismo uso de punteros que vimos en el motor.
- `"timeout"` y `"t"` permiten escribir `--timeout` o `-t`.
- `30*time.Second` es el valor inicial.
- La última cadena aparece en la ayuda.

Prueba mentalmente `-t 500ms`. Cuando se ejecuta `RunE`, el campo ya contiene medio segundo. Si escribes `-t cinco`, Cobra detecta que falta una duración válida antes de llamar al motor.

## Cómo llega Ctrl+C al motor

`signal.NotifyContext` crea un contexto que recibe la interrupción del teclado. Cobra lo conserva y `cmd.Context()` lo recupera. Al pasarlo a `SendContext`, el motor puede interrumpir una conexión o una lectura en curso. Al terminar, `stop()` libera los recursos de la señal.

Sigue con [la preparación de la petición](02-peticion.md).
