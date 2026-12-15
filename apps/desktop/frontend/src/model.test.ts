import { expect, test } from 'vitest' // Escribimos verificaciones rápidas.
import { render, screen } from '@testing-library/svelte' // Montamos componentes aislados.
import Tree from './Tree.svelte' // Probamos el árbol JSON.
import { blank, defaults, template, rows } from './model' // Reutilizamos modelos reales.
test('preserva separadores y excluye secretos de sesión', () => {
  // Probamos serialización.
  const tab = blank(defaults) // Creamos una petición limpia.
  tab.auth = 'Bearer'
  tab.secret = 'demo' // Usamos un token ficticio.
  tab.query = rows(['key=a=b'], '=') // Conservamos un signo igual interno.
  tab.headers = [{ key: 'X', value: 'private', on: false }] // Desactivamos la cabecera.
  expect(template(tab, true).headers).toEqual([]) // Excluimos el token literal.
  expect(template(tab).headers).toEqual(['Authorization: Bearer demo']) // Usamos el token al enviar.
  expect(template(tab).query).toEqual(['key=a=b']) // Verificamos los separadores.
})
test('representa las claves anidadas del JSON', () => {
  // Probamos una vista Svelte.
  render(Tree, { data: { user: { name: 'Ada' } } }) // Renderizamos un objeto de ejemplo.
  expect(screen.getByText('name')).toBeTruthy() // Buscamos el campo anidado.
})
