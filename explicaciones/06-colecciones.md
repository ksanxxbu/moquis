# 6. Guarda una petición y reutilízala

El historial te dice cuándo consultaste un servidor. La plantilla guarda las instrucciones para volver a hacer una petición. Una colección es una carpeta de plantillas JSON. Puedes abrir cada archivo en tu editor y revisar sus cambios con Git.

## Práctica con dos peticiones

Ejecuta estos comandos desde una carpeta de práctica vacía. Los tres primeros pasos funcionan sin internet.

```bash
# Guarda una consulta con un parámetro de búsqueda.
moquis save usuarios/01-listar GET '{{baseURL}}/users' -q 'id={{id}}'
# Guarda otra petición que usa el mismo identificador en la ruta.
moquis save usuarios/02-detalle GET '{{baseURL}}/users/{{id}}' -H 'Accept: application/json'
# Revisa los archivos en el orden en que se ejecutarían.
moquis collection list usuarios
```

Las comillas simples conservan las llaves y los espacios. Moquis crea la carpeta y añade la extensión .json si falta. Si un nombre está ocupado, abre el archivo en tu editor para modificarlo. El primer archivo contiene lo siguiente.

```json
{
  "method": "GET",
  "url": "{{baseURL}}/users",
  "query": [
    "id={{id}}"
  ]
}
```

## Crea un entorno

Junto a la carpeta usuarios, crea un archivo llamado `demo.json`. La carpeta de la colección debe contener únicamente plantillas. Guarda las variables como texto, incluso los números.

```json
{
  "baseURL": "https://jsonplaceholder.typicode.com",
  "id": "1"
}
```

Estos comandos sí consultan una API pública. El primero sustituye las variables y termina pidiendo la ruta `/users/1`. El segundo ejecuta ambos archivos en orden alfabético.

```bash
# Ejecuta la plantilla de detalle.
moquis run usuarios/02-detalle --env demo -v
# Ejecuta la carpeta completa con las mismas variables.
moquis collection run usuarios --env demo -v
# Consulta los tres envíos recientes.
moquis history -n 3
```

Cambia el valor de id a "2" y repite el primer comando. La plantilla sigue siendo la misma. Puedes tener otro archivo llamado local.json con otra baseURL y elegirlo mediante `--env local`.

## ¿Qué hace Go?

En [collection.go](../apps/cli/collection.go) `json.MarshalIndent` convierte la estructura a texto JSON legible. `json.Unmarshal` realiza el camino inverso al cargar la plantilla. Las etiquetas de los campos en [Template](../core/collection/template.go) indican qué nombre tendrá cada propiedad. La opción `omitempty` omite campos vacíos al guardar.

`Resolve` encuentra nombres como `{{baseURL}}` y busca su valor en un mapa. En `value, ok := values[key]`, el primer resultado es el texto. El segundo indica si la clave existe. Por eso puede distinguir una variable vacía de una que olvidaste definir. La sustitución es literal, de una sola pasada. Si insertas texto en un cuerpo JSON, debes cuidar el escape de comillas. Para parámetros de URL usa `-q` y el motor los codificará.

`runFiles` lee y resuelve todas las plantillas antes de comenzar. Una variable ausente detiene el lote antes del primer envío. Después usa el mismo método `send` de los comandos GET o POST. Puedes sobrescribir cabeceras, parámetros y cuerpo con las opciones habituales. Para guardar una respuesta en disco utiliza `-o` con una petición individual.

## Límites de esta versión

- Una colección ejecuta archivos .json del nivel actual. Las subcarpetas se pueden ejecutar por separado.
- Revisa las plantillas antes de ejecutar un lote. Puede contener POST, PUT, PATCH o DELETE. Un error de ejecución detiene los envíos pendientes. Los cambios anteriores en el servidor permanecen. Los códigos 404 y 500 son respuestas HTTP y permiten continuar.
- Cada petición crea su propio cliente. `--cookies` mantiene la sesión durante los saltos de esa petición. No comparte sesión entre archivos.
- Las plantillas y los entornos son archivos de texto. Evita incluir secretos en archivos versionados. Puedes usar referencias a variables y mantener el entorno privado fuera del repositorio. Las opciones de autenticación de un lote se aplican a todas sus peticiones.
