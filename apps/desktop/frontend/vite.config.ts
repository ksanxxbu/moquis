import { defineConfig } from 'vitest/config' // Compartimos la configuración de pruebas.
import { svelte } from '@sveltejs/vite-plugin-svelte' // Compilamos componentes.
export default defineConfig({
  plugins: [svelte()],
  test: { include: ['src/**/*.test.ts'], environment: 'jsdom' },
  resolve: { conditions: ['browser'] },
}) // Usamos el DOM en las pruebas.
