# 08 · Cómo se divide la aplicación

Para ubicar un cambio, pregúntate quién lo necesita. El color de Enviar le interesa a Svelte. La apertura de una ventana para guardar una respuesta le corresponde al escritorio. Preparar una petición le interesa también a la terminal.

## Sigue el código en [http.go](../apps/desktop/http.go)

En `http.go` sigue `Send` hasta `prepare`. Abre [el servicio compartido](../services/request.go) y localiza `Prepare`. El adaptador traduce lo que llega de la pantalla a los datos que acepta el servicio. El motor HTTP puede trabajar sin saber qué pestaña está abierta.

## Pruébalo

Imagina una tercera interfaz. Anota qué reutilizarías para enviar una petición y qué tendrías que escribir para mostrar el resultado. Comprueba tu respuesta siguiendo las flechas de [este diagrama](../docs/DESKTOP.md#diseño-y-arquitectura).

[Índice](README.md) · [Siguiente capítulo](09-svelte.md)
