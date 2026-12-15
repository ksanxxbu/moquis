# 11 · Cómo llega un clic a Go

El puente de Wails conecta dos lenguajes. En TypeScript, `api` permite acceder a métodos del objeto Go registrado en la ventana. El contrato describe qué recibe y qué devuelve cada método. Los datos cruzan como valores serializables.

## Sigue el código en [model.ts](../apps/desktop/frontend/src/model.ts)

Sigue `input` en el modelo y `Send` en [http.go](../apps/desktop/http.go). En `func (a *App) Send(in Input)`, la letra a representa la instancia de App que atiende la llamada. El asterisco permite trabajar con la instancia compartida. El argumento in contiene los datos de este envío.

## Pruébalo

Compara `Preview` y `Send`. El primero calcula una dirección. El segundo inicia la comunicación HTTP. Busca qué devuelve cada uno y por qué el visor necesita más datos que la vista previa.

[Índice](README.md) · [Siguiente capítulo](12-css-y-temas.md)
