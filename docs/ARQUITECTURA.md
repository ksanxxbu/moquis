# Propuesta técnica de Moquis

Moquis sería un cliente HTTP de escritorio inspirado en Bruno y Postman. Su motor en Go se podría reutilizar desde el escritorio, una CLI y, si surge la necesidad, un servidor. Esta propuesta actualiza el stack de [PLAN_PORTFOLIO.md](../PLAN_PORTFOLIO.md), donde quedó registrada la idea inicial con Rust y Tauri.

## Elección del stack

**Go + Svelte + Wails** equilibra el aprendizaje con el tiempo disponible antes de solicitar prácticas. Go permite practicar concurrencia, cancelación mediante contextos, serialización, gestión de conexiones y manejo explícito de errores. La biblioteca estándar cubre HTTP y las pruebas del motor. Rust requeriría aprender también ownership, borrowing y lifetimes durante el proyecto.

Svelte aporta componentes reactivos con TypeScript. CSS nativo con variables permite construir una identidad visual propia. Wails conecta la interfaz web con Go en una aplicación de escritorio.

| Alternativa | Valoración orientativa para Moquis |
| --- | --- |
| Electron + React + TypeScript | Curva baja si ya conoces JavaScript y React |
| Tauri + Rust + React | Curva alta mientras aprendes Rust |
| Go + Svelte + Wails | Curva media y opción recomendada |
| Go + Vue + Wails | Alternativa si prefieres Vue |
| C# + Avalonia | Curva media |
| Kotlin + Compose Multiplatform | Curva media a alta |
| C++ + Qt | Curva muy alta |
| Python + PySide6 | Curva baja a media |

Electron incluye Chromium. Tauri y Wails usan la WebView del sistema. El consumo real depende de la implementación. La originalidad del proyecto se puede demostrar con el diseño del motor y el problema que resuelve.

| Área | Propuesta |
| --- | --- |
| Motor y cliente HTTP | Go y `net/http` |
| Escritorio | Wails |
| Interfaz | Svelte 5 y TypeScript |
| Estilos e iconos | CSS nativo y Lucide |
| Editor | CodeMirror 6 |
| Persistencia local | SQLite |
| Colecciones versionables | Archivos JSON |
| CLI | `flag` o Cobra según el alcance |
| Pruebas del motor | `testing` y `httptest` |
| Pruebas del frontend | Vitest |
| Gestor del frontend | pnpm |
| Integración continua | GitHub Actions |
| Organización | Monorepo con arquitectura hexagonal simplificada |

Docker, los microservicios, Redis, Kubernetes, un ORM y un framework de backend quedan fuera de la primera versión.

## Separación del motor y las interfaces

El motor recibe los datos de una petición y devuelve el resultado. Puede encargarse de HTTP, autenticación, sustitución de variables, colecciones, historial y procesamiento de respuestas. El código de Wails, Svelte, la terminal y el servidor queda en las aplicaciones que lo usan. Así se puede probar el motor sin abrir una interfaz gráfica y reutilizarlo al cambiar de frontend. La persistencia en SQLite y archivos queda en `storage/`.

| Forma de usar el motor | Comunicación | Cuándo elegirla |
| --- | --- | --- |
| Escritorio | Svelte llama a Go por el puente de Wails | Primera aplicación gráfica. Se distribuye como una aplicación y no requiere abrir un puerto HTTP local |
| CLI | La CLI llama al motor directamente desde Go | Primera forma de comprobar que el motor funciona por separado |
| Servidor independiente | Una API REST conecta clientes escritos en cualquier lenguaje | Cuando haya un cliente externo, un navegador o un uso remoto concreto |

Cambiar Svelte por Vue solo afectaría a la integración y a la interfaz. Una aplicación externa que quiera consumir el motor sin usar Go necesitaría un contrato de comunicación, como una API REST documentada con OpenAPI. El servidor añade gestión del proceso y del puerto, autenticación y control de acceso a credenciales y recursos locales. También permitiría atender varios clientes, como una interfaz web, una extensión de VS Code o una interfaz de terminal.

## Estructura del monorepo

| Ruta | Responsabilidad prevista |
| --- | --- |
| `core/request/` y `core/response/` | Ejecutar peticiones y procesar respuestas |
| `core/collection/` y `core/environment/` | Colecciones y variables de entorno |
| `core/history/` y `core/auth/` | Historial y autenticación |
| `storage/sqlite/` y `storage/filesystem/` | Persistencia local |
| `apps/desktop/main.go` | Integración de escritorio con Wails |
| `apps/desktop/frontend/` | Interfaz en Svelte |
| `apps/cli/` | Aplicación de terminal |
| `apps/server/` | Adaptador REST opcional |
| `docs/` y `examples/` | Documentación y colecciones de ejemplo |
| `go.mod`, `README.md` y `LICENSE` | Módulo Go, presentación y licencia |

## Orden de desarrollo

1. Construir el motor HTTP y probar respuestas, errores, tiempos de espera y cancelación.
2. Crear una CLI pequeña que haga una petición real. Los comandos propuestos son `moquis get https://example.com/users`, `moquis run users/get-users`, `moquis collection run users` y `moquis run users/get-users --env development`. Los tres últimos pueden esperar a que existan colecciones y entornos.
3. Conectar Svelte y Wails al mismo motor para construir la aplicación de escritorio.
4. Añadir persistencia, colecciones, entornos, comparación de respuestas, importación, exportación y automatización.
5. Añadir el servidor independiente si aparece un cliente externo que necesite consumirlo.

## Borrador para el CV

Usar los puntos que correspondan a funcionalidades implementadas y verificadas.

**Moquis — Motor HTTP multiplataforma de código abierto**  
*Go · Svelte · TypeScript · Wails · SQLite*

- Diseñé un motor HTTP independiente en Go con arquitectura hexagonal.
- Reutilicé el mismo motor en una aplicación de escritorio y una CLI.
- Implementé ejecución concurrente de peticiones, cancelación y tiempos de espera.
- Diseñé colecciones compatibles con control de versiones.
- Automaticé pruebas unitarias y de integración mediante GitHub Actions.
