# 07 · Qué es Wails y cómo funciona

Imagina que pulsas Enviar. El botón vive en una página que se dibuja dentro de la ventana. Esa parte se llama WebView. En Linux usamos WebKitGTK para mostrarla. Go se encarga de hablar con el servidor.

## Sigue el código en [main.go](../apps/desktop/main.go)

Busca `Bind`. Ahí conectamos el objeto de Go con la ventana. Wails permite que JavaScript pida a ese objeto ejecutar métodos. La API que estás probando es otro programa y puede estar apagada aunque la ventana funcione perfectamente.

## Pruébalo

Abre `./bin/moquis-desktop` sin arrancar la API de ejemplo. Prueba un GET a `http://127.0.0.1:18323/users/42`. Arranca `go run ./examples` en otra terminal y repite. Si el puerto estaba libre, pasarás de un error de conexión a un 200.

[Índice](README.md) · [Siguiente capítulo](08-estructura-desktop.md)
