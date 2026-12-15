# 29 · Cómo probar un recorrido completo

Playwright controla Chromium como lo haría una persona. La prueba abre un archivo, escoge un entorno, pulsa Enviar y comprueba que aparecen 200 OK y Ada. Se repite a cinco anchos para detectar problemas en ventanas distintas.

## Sigue el código en [desktop.spec.ts](../apps/desktop/frontend/e2e/desktop.spec.ts)

Busca `addInitScript`. Ahí se prepara un sustituto del puente de Wails con respuestas conocidas. Así se puede comprobar la pantalla sin red. Las [pruebas de Go](../apps/desktop/app_test.go) verifican el adaptador por separado. Una [captura nativa](../docs/screenshots/native.png) muestra otro GET de prueba en WebKitGTK.

## Pruébalo

En apps/desktop/frontend, con Chromium de Playwright instalado, ejecuta `pnpm run build` y luego `pnpm run test:e2e`. Para comprobar también el puente real abre el ejecutable y sigue la [primera sesión](../docs/DESKTOP.md#primera-sesión). Un fallo exclusivo de la ventana nativa merece revisar Wails y WebKitGTK.

[Índice](README.md) · [Siguiente capítulo](30-compilacion-desktop.md)
