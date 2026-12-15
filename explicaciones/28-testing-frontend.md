# 28 · Cómo leer las pruebas de Vitest

Una prueba pequeña prepara datos, ejecuta una acción y compara el resultado con lo esperado. `expect` indica qué observamos. `toEqual` comprueba que el contenido coincida con el ejemplo esperado.

## Sigue el código en [model.test.ts](../apps/desktop/frontend/src/model.test.ts)

La primera prueba usa un token ficticio. Compara las cabeceras que se preparan para guardar y las que se envían. Comprueba también que `key=a=b` conserva su segundo signo igual. La segunda usa `render` para montar el árbol JSON y busca una clave anidada en la pantalla.

## Pruébalo

Desde la raíz entra con `cd apps/desktop/frontend` y ejecuta `pnpm run test`. Antes de leer el resultado, predice qué comprobación fallaría si la plantilla guardada incluyera el token. Sería la que espera una lista vacía de cabeceras.

[Índice](README.md) · [Siguiente capítulo](29-testing-integracion.md)
