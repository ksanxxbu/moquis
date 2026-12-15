# 20 · Cómo detener una petición

Cada envío tiene un identificador. `context.WithCancel` crea un contexto y una función para avisar que esa operación debe detenerse. Go guarda la función asociada al identificador para encontrarla cuando pulsas Esc.

## Sigue el código en [http.go](../apps/desktop/http.go)

Busca `Cancel` y las llamadas a `Lock` y `Unlock`. El candado protege los datos que varios envíos pueden consultar o cambiar a la vez. La espera de red debe ocurrir con el candado libre para que se pueda pedir la cancelación.

## Pruébalo

Inicia dos GET a /slow en pestañas distintas. Cancela uno. El otro debe terminar normalmente. Recuerda que cancelar la espera local no deshace una escritura que el servidor ya haya realizado.

[Índice](README.md) · [Siguiente capítulo](21-pestanas.md)
