import { defineConfig } from '@playwright/test' // Configuramos pruebas reales de navegador.
export default defineConfig({
  testDir: './e2e',
  workers: 1,
  use: {
    baseURL: 'http://127.0.0.1:4192',
    launchOptions: { executablePath: process.env.MOQUIS_BROWSER },
  },
  webServer: { command: 'pnpm exec vite preview --host 127.0.0.1 --port 4192', port: 4192 },
}) // Servimos los recursos compilados.
