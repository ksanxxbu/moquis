# Moquis Desktop · Guía de uso

## Primera sesión

En la raíz del repositorio ejecuta `go run ./examples`. Abre otra terminal y ejecuta `./bin/moquis-desktop`. En la ventana selecciona la carpeta [examples/demo](../examples/demo), el entorno local.json y la petición users/profile.json. Pulsa Ctrl+Enter. Deberías ver el perfil de Ada, ID 42, y un estado 200.

Puedes probar una URL inexistente para obtener un 404, enviar users/create.json para ver un 201 y usar `http://127.0.0.1:18323/slow` para cancelar durante diez segundos. La API se cierra con Ctrl+C desde su terminal.

## Teclado

| Acción | Teclas |
| --- | --- |
| Enviar, cancelar | Ctrl+Enter, Esc |
| Crear, cerrar, recuperar archivo cerrado | Ctrl+T, Ctrl+W, Ctrl+Shift+T |
| Siguiente pestaña, anterior | Ctrl+Tab, Ctrl+Shift+Tab |
| Guardar, guardar copia | Ctrl+S, Ctrl+Shift+S |
| Buscar archivo, abrir carpeta | Ctrl+O, Ctrl+Shift+O |
| Enfocar dirección, ocultar lateral | Ctrl+L, Ctrl+B |
| Buscar en editor, explorar colección | Ctrl+F, Ctrl+Shift+F |
| Paleta y ajustes | Ctrl+K, Ctrl+, |
| Formatear JSON | Alt+Shift+F |

Puedes arrastrar los separadores o enfocarlos con Tab y pulsar flechas. Un doble clic restablece su tamaño. Usa la paleta para duplicar o renombrar la pestaña. El menú de cada archivo cambia su ruta dentro de la carpeta. Un directorio debe estar vacío antes de eliminarlo.

## Datos y privacidad

| Ubicación | Qué contiene |
| --- | --- |
| Carpeta de trabajo | Plantillas JSON editables y archivos de entorno |
| Perfil de Moquis | history.db, workspace y desktop.json |
| Almacenamiento local de la WebView | Preferencias y referencias para la sesión |
| Memoria del proceso | Respuestas originales, cookies de sesión, autenticación y variables secretas |

El perfil predeterminado de Linux está en ~/.config/moquis. La variable MOQUIS_HOME permite aislar los archivos de Go. El historial registra origen, método, estado, tamaño, fecha y duración. Al abrir una fila se recuperan el origen y el método. Se omiten ruta, cuerpo y consulta. En la búsqueda puedes escribir un servidor, método, código o fecha en formato AAAA-MM-DD.

Las plantillas son texto legible. Evita pegar secretos en URL, contenido libre, cabeceras personalizadas y variables públicas. La detección de nombres sensibles es una ayuda limitada. Usa referencias como `{{token}}` y completa el valor en Secretos de sesión. Basic requiere referencias tanto para el usuario como para la contraseña al guardar. El modo privado evita el historial. Revisa los destinos de un lote antes de enviarlo. Los cambios ya aplicados por un servidor permanecen al cancelar.

## Formato y compatibilidad

Los campos centrales son method, url, headers, query y body. Las filas activas se guardan como cadenas y la última clave repetida prevalece. El escritorio añade mode, autoContent, disabledHeaders y disabledQuery. La CLI usa los campos activos y respeta timeout en segundos, max en MiB, hops, stop, cookies, private y basic. Los flags explícitos de consola permiten sobrescribir ajustes. Para Form escribe pares separados por & con el formato URL-encoded. Para ejecutarlos desde la terminal consulta la [guía de colecciones](../explicaciones/06-colecciones.md).

## Diseño y arquitectura

La barra lateral presenta recursos del proyecto. El editor y la respuesta ocupan paneles independientes. La hoja de estilos usa variables para superficies, bordes, texto, acento y estados. La tipografía general es IBM Plex Sans y el código utiliza Fira Code. El tema automático sigue al sistema. En ventanas estrechas los paneles pasan a una columna.

```mermaid
flowchart LR
  S[Svelte] --> W[Wails]
  W --> P[Servicios Go]
  C[CLI] --> P
  P --> H[Motor HTTP]
  P --> D[(SQLite)]
  W --> F[Carpeta JSON]
  C --> F
```

Los servicios compartidos preparan los datos HTTP y registran el resumen. Cada interfaz mantiene su propia coordinación de archivos. Go entrega una vista previa de hasta 1 MiB y retiene el original para descargarlo. El editor de texto se carga bajo demanda. Una petición usa 30 segundos, 10 MiB y diez saltos por defecto. Cambiar los límites crea una nueva sesión de cookies en esa pestaña.

## Guion de demostración de 90 segundos

- **0–15 s**. Abre demo, elige local.json y muestra la variable baseURL.
- **15–30 s**. Ejecuta profile.json, inspecciona el árbol y mira las cabeceras.
- **30–45 s**. Abre create.json, edita el cuerpo en una copia y envía el POST.
- **45–60 s**. Envía /slow, cambia de pestaña, regresa y cancela el envío.
- **60–75 s**. Ejecuta el mismo perfil desde la CLI y actualiza Historial.
- **75–90 s**. Muestra el diagrama e identifica qué comparten las interfaces y qué resuelve cada una.

## Verificación y límites

Las pruebas de Chromium usan un adaptador controlado. Los tests de Go usan servidores locales. La comprobación nativa en WebKitGTK es independiente. Para regenerar las capturas ejecuta `MOQUIS_SHOTS=1 pnpm run test:e2e` después de compilar el frontend. Verifica manualmente los diálogos de archivos, el foco del teclado y la posición de ventana en tu gestor de escritorio. Las mediciones de rendimiento del plan son objetivos pendientes de evaluación formal.
