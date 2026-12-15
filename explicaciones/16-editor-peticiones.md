# 16 · De un formulario a una petición HTTP

Un GET puede llevar una dirección, parámetros y cabeceras. En el ejemplo de Ada, `lang=es` es un parámetro de la URL. `Accept: application/json` es una cabecera que indica qué formato preferimos recibir.

## Sigue el código en [model.ts](../apps/desktop/frontend/src/model.ts)

Busca `rows` y `template`. La primera convierte texto en filas editables. La segunda reúne los datos de la pestaña. Una fila desactivada permanece disponible para editarla y se excluye del envío. El modo de guardado también tiene que separar las credenciales de sesión.

## Pruébalo

Abre [profile.json](../examples/demo/users/profile.json) con el entorno local. Desactiva details y mira la dirección previa. Vuelve a activarlo. Prueba una fila con valor a=b para entender por qué solo se separa por el primer signo igual.

[Índice](README.md) · [Siguiente capítulo](17-codemirror.md)
