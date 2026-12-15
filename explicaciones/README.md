# Aprende Moquis desde la terminal y el escritorio

Empieza con estos dos comandos. Funcionan sin conexión desde cualquier carpeta de tu cuenta.

```bash
# Comprueba qué versión de Moquis estás usando.
moquis version
# Muestra las opciones disponibles para GET.
moquis get --help
```

La versión actual se llama `dev` porque es una compilación de desarrollo. La fase 2 del plan indica una etapa de trabajo, no un número de lanzamiento.

## Recorrido de aprendizaje

1. [De la terminal a Go](01-terminal.md) explica cómo Cobra entiende lo que escribes.
2. [Cómo se construye una petición](02-peticion.md) explica cabeceras, parámetros, autenticación, cookies y redirecciones.
3. [Cómo se muestra la respuesta](03-respuesta.md) explica colores, JSON, archivos y errores.
4. [Cómo probar, compilar e instalar](04-pruebas.md) explica qué comprueban las pruebas y cómo actualizar el ejecutable.
5. [Historial](05-historial.md) explica qué se guarda en SQLite.
6. [Colecciones](06-colecciones.md) explica cómo reutilizar las peticiones.

## Moquis Desktop

Para practicar, prepara la [API local y la ventana](../docs/DESKTOP.md#primera-sesión). Los comandos parten de la raíz del proyecto salvo que el capítulo indique otra carpeta.

7. [Qué es Wails y cómo funciona](07-wails.md)
8. [Cómo se divide la aplicación](08-estructura-desktop.md)
9. [Cómo leer un componente de Svelte](09-svelte.md)
10. [Tipos, interfaces y objetos](10-typescript.md)
11. [Cómo llega un clic a Go](11-comunicacion-go-svelte.md)
12. [Colores y temas con CSS](12-css-y-temas.md)
13. [Cómo se reparte el espacio](13-layout.md)
14. [Props, eventos y reutilización](14-componentes.md)
15. [Qué se actualiza al cambiar de pestaña](15-reactividad.md)
16. [De un formulario a una petición HTTP](16-editor-peticiones.md)
17. [Cómo se monta el editor de código](17-codemirror.md)
18. [Cómo interpretar una respuesta](18-respuestas.md)
19. [Promesas, async y await](19-asincronia.md)
20. [Cómo detener una petición](20-cancelacion.md)
21. [Cómo se mantiene cada sesión por separado](21-pestanas.md)
22. [Carpetas, plantillas y conflictos](22-colecciones-desktop.md)
23. [Cómo obtiene valores una plantilla](23-entornos-desktop.md)
24. [Qué recuerda SQLite después de enviar](24-historial-desktop.md)
25. [Qué permanece al cerrar la ventana](25-preferencias.md)
26. [Una interfaz en dos idiomas](26-internacionalizacion.md)
27. [Usar Moquis con el teclado](27-accesibilidad.md)
28. [Cómo leer las pruebas de Vitest](28-testing-frontend.md)
29. [Cómo probar un recorrido completo](29-testing-integracion.md)
30. [Cómo construir el ejecutable de Linux](30-compilacion-desktop.md)
31. [El recorrido completo de Moquis Desktop](31-arquitectura-final.md)

## Primera práctica en la terminal

Los ejemplos de red usan una API pública de demostración. Necesitan internet. Para practicar sin internet usa las pruebas del capítulo 4.

```bash
# Pide un artículo y muestra también el estado, el tamaño y el tiempo.
moquis get https://jsonplaceholder.typicode.com/posts/1 -v
# Pide una lista filtrada por el usuario 2.
moquis get https://jsonplaceholder.typicode.com/posts -q userId=2
# Simula el alta de un artículo enviando un objeto JSON.
moquis post https://jsonplaceholder.typicode.com/posts -b '{"title":"Hola","userId":2}' -v
```

Observa qué cambia al quitar `-v`. El cuerpo sigue ahí. Los detalles de la transferencia se ocultan.

## Referencia rápida

GET, POST, PUT, PATCH y DELETE comparten estas opciones. Los nombres de los comandos se escriben en minúsculas.

| Opción | Uso |
|---|---|
| `--body`, `-b` | Texto o JSON enviado al servidor |
| `--header`, `-H` | Una cabecera por aparición |
| `--query`, `-q` | Un parámetro por aparición |
| `--bearer` o `--basic` | Token o credenciales |
| `--cookie` | Una cookie inicial por aparición |
| `--cookies` | Recordar cookies durante la ejecución |
| `--no-redirects` | Detenerse en la primera redirección |
| `--max-redirects` | Hasta 10 saltos por defecto |
| `--timeout`, `-t` | Hasta 30 segundos por defecto |
| `--max-bytes` | Hasta 10 485 760 bytes de cuerpo por defecto |
| `--verbose`, `-v` | Mostrar detalles HTTP |
| `--no-color` | Desactivar el color del estado |
| `--pretty` o `--raw` | Elegir JSON con sangría o bytes originales |
| `--output`, `-o` | Crear un archivo nuevo |
| `--help`, `-h` | Consultar la ayuda |

## Fase 3. Persistencia

5. [Historial local y SQLite](05-historial.md) explica qué se recuerda entre ejecuciones y cómo consultar o borrar tus datos.
6. [Peticiones, colecciones y entornos](06-colecciones.md) guía una práctica completa con dos plantillas y un entorno de ejemplo.
