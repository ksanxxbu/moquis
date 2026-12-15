# 31 · El recorrido completo de Moquis Desktop

Piensa en el GET de Ada. Svelte recuerda la pestaña. El modelo reúne método, URL, parámetros y opciones. Wails entrega esos datos a Go. El servicio resuelve las variables y el cliente hace la petición. Cuando vuelve la respuesta, Go genera un resumen para el historial si corresponde y el visor presenta el resultado.

## Sigue el código en [request.go](../services/request.go)

La terminal puede usar el mismo servicio porque este recibe datos HTTP independientes de una ventana. Si falla la dirección en ambas interfaces, revisa primero la plantilla, el entorno y la preparación. Si la terminal funciona y el visor muestra algo inesperado, compara lo que sale del puente con lo que lee el componente.

## Pruébalo

Arranca la demo y ejecuta desde la raíz `./bin/moquis run examples/demo/users/profile --env examples/demo/env/local`. Repite desde la ventana. Busca el mismo nombre y el mismo id. Para una entrevista, explica dónde añadirías una validación compartida y dónde cambiarías solo el color de un estado.

[Índice](README.md)
