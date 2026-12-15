import { test, expect } from '@playwright/test' // Ejecutamos Chromium con un adaptador controlado.
for (const width of [900, 1024, 1366, 1440, 1920]) {
  // Cubrimos resoluciones de escritorio.
  test('Flujo de escritorio ' + width, async ({ page }) => {
    // Probamos ambos idiomas y temas.
    await page.setViewportSize({
      width,
      height: width === 900 ? 600 : width === 1920 ? 1080 : width === 1440 ? 900 : 768,
    }) // Fijamos dimensiones.
    await page.addInitScript(() => {
      // Inyectamos datos exclusivamente en la prueba.
      const files = ['users/', 'users/profile.json', 'users/create.json', 'env/', 'env/local.json'] // Carpeta controlada.
      const templates: Record<string, object> = {
        'users/profile.json': {
          method: 'GET',
          url: '{{baseURL}}/users/{{id}}',
          query: ['lang=es', 'details=true'],
          headers: ['Accept: application/json'],
        },
        'users/create.json': {
          method: 'POST',
          url: '{{baseURL}}/users',
          body: '{"name":"Ada","role":"developer"}',
        },
        'env/local.json': { id: '42', baseURL: 'http://127.0.0.1:18323' },
      } // Plantillas de ejemplo.
      Object.assign(window, {
        go: {
          main: {
            App: {
              Ready: async () => 'Moquis Desktop · dev',
              Workspace: async () => '/demo',
              List: async () => files,
              Read: async (path: string) => [JSON.stringify(templates[path]), '1'],
              Release: () => {},
              ClearCookies: () => {},
              History: async () => [
                {
                  id: 1,
                  url: 'http://127.0.0.1:18323',
                  method: 'GET',
                  status: 200,
                  size: 118,
                  ms: 12,
                  date: '2026-12-14 19:30:00',
                },
              ],
              Send: async () => ({
                status: '200 OK',
                code: 200,
                body: '{"id":42,"name":"Ada","role":"developer","active":true,"projects":["Moquis","Atlas"],"team":{"name":"Platform","members":4}}',
                headers: {},
                type: 'application/json',
                kind: 'text',
                size: 118,
                ms: 12,
              }),
            },
          },
        },
      }) // Aislamos la interfaz de servicios externos.
      localStorage.setItem(
        'moquis-session',
        JSON.stringify({ prefs: { lang: 'es', theme: 'dark' } }),
      ) // Elegimos un inicio reproducible.
    })
    await page.goto('/') // Abrimos la aplicación.
    await page.getByText('profile.json').click() // Abrimos una pestaña guardada.
    await page.getByLabel('Environment').selectOption('env/local.json') // Elegimos entorno.
    await page.getByRole('button', { name: 'Enviar' }).click() // Solicitamos la respuesta.
    await expect(page.getByText('200 OK')).toBeVisible() // Revisamos el estado.
    await expect(page.locator('.cm-content')).toContainText('Ada') // Verificamos el cuerpo.
    async function shot(name: string) {
      if (width === 1440 && process.env.MOQUIS_SHOTS)
        await page.screenshot({ path: '../../../docs/screenshots/' + name + '.png' })
    } // Guardamos ejemplos solo bajo petición.
    await shot('dark') // Documentamos el tema oscuro.
    await page.locator('button[title="Ctrl+,"]').click() // Abrimos ajustes.
    await shot('settings') // Mostramos las opciones.
    await page.locator('dialog select').nth(1).selectOption('light') // Cambiamos el tema.
    await page.locator('dialog select').first().selectOption('en') // Cambiamos el idioma.
    await page.keyboard.press('Escape') // Cerramos el diálogo.
    await expect(page.getByRole('button', { name: 'Send', exact: true })).toBeVisible() // Comprobamos la traducción.
    await shot('light') // Guardamos la variante clara.
    await page.getByText('create.json').click() // Abrimos la petición POST.
    await page.getByRole('button', { name: 'Body', exact: true }).first().click() // Abrimos el editor.
    await expect(page.locator('.cm-content')).toContainText('Ada') // Verificamos el borrador.
    await shot('editor') // Mostramos CodeMirror.
    await page.locator('button[title="History"]').click() // Abrimos la actividad.
    await expect(page.getByTitle('2026-12-14 19:30:00')).toBeVisible() // Mostramos SQLite simulado.
    await shot('history') // Capturamos el historial.
    await page.locator('button[title="Collections"]').click() // Regresamos al explorador.
    await page.locator('button[title="Run collection"]').click() // Mostramos el selector de lote.
    await shot('batch') // Documentamos el selector.
    await page.keyboard.press('Escape') // Regresamos al documento.
    await expect(page.locator('main')).toBeVisible() // Verificamos el panel.
  })
}
