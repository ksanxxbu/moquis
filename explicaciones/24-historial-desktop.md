# 24 · Qué recuerda SQLite después de enviar

SQLite guarda filas en un archivo local llamado history.db. Una fila resume una ejecución. Incluye el origen, método, estado, duración, tamaño y fecha. El origen de la demo es `http://127.0.0.1:18323`. La ruta /users/42 y los parámetros quedan fuera.

## Sigue el código en [history.go](../services/history.go)

Busca `RecordHistory` y luego `History` en [el adaptador](../apps/desktop/http.go). Uno escribe y el otro consulta. La interfaz empieza con un límite de 50 filas. Para ver más resultados aumenta el límite. Es una forma sencilla de cargar el historial por partes.

## Pruébalo

Envía la petición de Ada, busca 200 y abre la fila. Observa qué parte de la dirección se recuperó. Repite en modo privado y verifica que el envío nuevo no aparece. Para repetir una petición completa abre su plantilla.

[Índice](README.md) · [Siguiente capítulo](25-preferencias.md)
