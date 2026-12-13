# Moquis y mi portfolio para prácticas profesionales

Mi objetivo es presentar dos proyectos terminados que pueda demostrar y explicar en una entrevista. El primero será **Moquis**, un cliente HTTP de escritorio. El segundo será una **plataforma de monitoreo de servicios** cuya API podré probar con Moquis.

## Por qué construir Moquis

La idea es crear una herramienta ligera, local y sin cuentas para desarrollar y depurar APIs REST, inspirada en Bruno, Postman e Insomnia. Es un problema familiar para muchos entrevistadores. Una demostración permite explicar decisiones sobre redes, persistencia e interfaces que van más allá de un CRUD convencional.

Construirlo desde cero implica diseñar la aplicación, su arquitectura y su lógica de negocio. Para HTTP, TLS y edición de código conviene aprovechar bibliotecas existentes.

| Funcionalidad | Qué puedo demostrar en una entrevista |
| --- | --- |
| Envío de peticiones HTTP | Protocolos de comunicación y redes |
| Editor de JSON | Integración de herramientas y validación |
| Gestión de colecciones | Modelado de datos y persistencia |
| Variables de entorno | Procesamiento de cadenas y configuración |
| Autenticación | Manejo de tokens y cabeceras HTTP |
| Historial de peticiones | Bases de datos locales |
| Pestañas múltiples | Gestión de estado complejo |
| Visualización de respuestas | Procesamiento y presentación de datos |
| Aplicación de escritorio | Desarrollo multiplataforma |
| Pruebas automatizadas | Calidad de software |

## Tecnologías propuestas

| Tecnología | Uso en Moquis |
| --- | --- |
| Tauri 2 | Aplicación de escritorio |
| Rust | Motor de peticiones HTTP asíncronas |
| React | Interfaz de usuario |
| TypeScript | Tipado y lógica del frontend |
| Tailwind CSS | Estilos |
| Zustand | Gestión de estado |
| SQLite | Persistencia local |
| CodeMirror | Editor de código |
| Vitest | Pruebas del frontend |
| GitHub Actions | Integración continua |

Tauri y Rust pueden distinguir el proyecto en el CV. Si aprender Rust pone en riesgo la fecha para solicitar prácticas, considerar Electron con TypeScript.

## Plan de desarrollo de Moquis

### V1 — Primera versión publicable

La primera demostración debe permitir crear una petición, enviarla, entender el resultado y volver a ejecutarla desde el historial.

- [ ] Admitir GET, POST, PUT, PATCH y DELETE.
- [ ] Editar parámetros de consulta.
- [ ] Configurar cabeceras personalizadas.
- [ ] Enviar un cuerpo en JSON.
- [ ] Autenticar peticiones con un token Bearer.
- [ ] Mostrar respuestas JSON con formato legible.
- [ ] Mostrar el código de estado HTTP.
- [ ] Mostrar el tiempo de respuesta y el tamaño.
- [ ] Conservar un historial local.
- [ ] Guardar peticiones para reutilizarlas.
- [ ] Explicar los errores y permitir cancelar peticiones en curso.

### V2 — Uso cotidiano

- [ ] Organizar peticiones en colecciones y carpetas.
- [ ] Usar variables de entorno.
- [ ] Abrir varias pestañas.
- [ ] Importar comandos cURL.
- [ ] Exportar colecciones.
- [ ] Admitir cuerpos de tipo `multipart/form-data`.
- [ ] Añadir atajos de teclado.
- [ ] Gestionar cookies.

### V3 — Funciones para distinguir el proyecto

Priorizar el **comparador visual de respuestas JSON**. En una entrevista podría ejecutar la misma petición en dos entornos y mostrar qué campos se añadieron, desaparecieron o cambiaron de valor. Es una demostración visual con un problema técnico interesante detrás.

- [ ] Comparar visualmente dos respuestas JSON.
- [ ] Guardar colecciones en archivos que se puedan versionar con Git.
- [ ] Generar interfaces de TypeScript a partir de respuestas JSON.
- [ ] Ejecutar peticiones consecutivas.
- [ ] Permitir definir pruebas automáticas sobre las respuestas.
- [ ] Importar especificaciones OpenAPI.
- [ ] Incorporar WebSockets.

Dejar para más adelante la sincronización en la nube, la colaboración entre usuarios, el soporte completo de OAuth, los plugins y los motores de scripting. La V1 ya es un buen punto para publicar y empezar a mostrar el proyecto.

## Segundo proyecto — Plataforma de monitoreo de servicios

Una herramienta inspirada en Uptime Kuma complementaría el trabajo de escritorio y frontend de Moquis. Permitiría demostrar conocimientos de backend, infraestructura, concurrencia y bases de datos.

- [ ] Consultar endpoints periódicamente.
- [ ] Registrar tiempos de respuesta.
- [ ] Detectar caídas de servicios.
- [ ] Mantener un historial de disponibilidad.
- [ ] Enviar notificaciones.
- [ ] Mostrar un panel en tiempo real.
- [ ] Autenticar usuarios.
- [ ] Guardar datos en PostgreSQL.
- [ ] Preparar el despliegue con Docker.
- [ ] Escribir pruebas de integración.

Para presentar ambos proyectos juntos, usar Moquis durante el desarrollo de la API de monitoreo. En la entrevista, ejecutar una petición guardada y mostrar cómo se reflejan los datos de la respuesta en el panel.

## Preparación para el portfolio

Antes de ampliar el alcance, revisar esta lista para cada proyecto.

- [ ] Escribir un README profesional en inglés.
- [ ] Incluir capturas de pantalla que muestren el flujo principal.
- [ ] Grabar una demostración de menos de dos minutos.
- [ ] Publicar instaladores de Moquis en GitHub Releases.
- [ ] Incluir pruebas automatizadas.
- [ ] Configurar la integración continua.
- [ ] Mantener un historial de commits organizado.
- [ ] Documentar las decisiones de arquitectura y sus motivos.
- [ ] Pulir la interfaz para que se sienta como un producto terminado.

## Borrador para el CV

Adaptar este texto a lo que esté implementado y probado al enviar la solicitud. Quitar las tecnologías y funcionalidades pendientes.

**Moquis — Cliente HTTP multiplataforma**  
*Rust · Tauri · React · TypeScript · SQLite*

- Desarrollé una aplicación de escritorio para el desarrollo y la depuración de APIs REST.
- Implementé un motor de peticiones HTTP asíncronas en Rust con autenticación, cancelación y manejo de errores.
- Diseñé un sistema de persistencia local para colecciones, entornos e historial de peticiones.
- Implementé pruebas automatizadas e integración continua mediante GitHub Actions.

## Comparación orientativa de ideas

Estas puntuaciones son una valoración subjetiva de la conversación, suponiendo proyectos estudiantiles de alcance y calidad similares. La ejecución pesa más que la categoría. Cada puntuación refleja el potencial para mostrar habilidades en el portfolio.

| Proyecto | Valoración |
| --- | --- |
| Calculadora | 2/10 |
| Aplicación de tareas | 3/10 |
| Aplicación del clima | 4/10 |
| CRUD de inventario | 5/10 |
| E-commerce | 7/10 |
| Chat en tiempo real | 8/10 |
| Cliente HTTP tipo Bruno | 9/10 |
| Sistema de monitoreo de servicios | 9/10 |
| Base de datos sencilla desde cero | 9/10 |

La prioridad es llegar a las entrevistas con dos proyectos utilizables, documentados y probados. Moquis también puede seguir siendo una herramienta de uso propio después de conseguir el primer empleo.
