# 25 · Qué permanece al cerrar la ventana

El perfil de Linux se guarda normalmente en `~/.config/moquis`. El archivo desktop.json contiene ajustes y medidas de la ventana. La carpeta elegida se recuerda en workspace. La interfaz también conserva referencias y preferencias en el almacenamiento local de la WebView.

## Sigue el código en [settings.go](../apps/desktop/settings.go)

Lee `Settings` y `SaveSettings`. Al guardar, Go reúne el tamaño y la posición con los datos de la interfaz. Al abrir, revisa si la ventana cabe en la pantalla actual. Una pestaña guardada puede reconstruirse desde su ruta. Un borrador sin archivo requiere decidir qué hacer antes de salir.

## Pruébalo

Activa la restauración, cambia el tema, abre profile.json y cierra normalmente. Al regresar comprueba el tema y la pestaña. Los secretos de sesión deben volver a introducirse. El texto que escribas directamente en una plantilla sí puede quedar en disco.

[Índice](README.md) · [Siguiente capítulo](26-internacionalizacion.md)
