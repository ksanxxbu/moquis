# 23 · Cómo obtiene valores una plantilla

Abre [la petición](../examples/demo/users/profile.json) y [el entorno](../examples/demo/env/local.json). La petición contiene `{{baseURL}}/users/{{id}}`. El entorno aporta la dirección del servidor y el texto 42. Al resolver las variables se obtiene `http://127.0.0.1:18323/users/42` antes de añadir la consulta.

## Sigue el código en [request.go](../services/request.go)

Sigue `Prepare` para ver cuándo se aplica el conjunto de valores. La plantilla puede seguir teniendo llaves después de enviarla. Así el mismo archivo sirve para varios servidores. Las variables públicas del entorno se escriben en JSON. Para credenciales usa referencias y los secretos de sesión.

## Pruébalo

Quita el entorno e intenta previsualizar la dirección. Identifica qué datos faltan. Vuelve a seleccionar local.json y revisa el resultado. Evita usar credenciales reales en este ejercicio.

[Índice](README.md) · [Siguiente capítulo](24-historial-desktop.md)
