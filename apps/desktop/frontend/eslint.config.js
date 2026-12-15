import ts from 'typescript-eslint' // Interpretamos TypeScript.
import svelte from 'eslint-plugin-svelte' // Interpretamos componentes.
export default [
  ...svelte.configs['flat/base'],
  { files: ['**/*.ts'], languageOptions: { parser: ts.parser } },
  { files: ['**/*.svelte'], languageOptions: { parserOptions: { parser: ts.parser } } },
  { rules: { 'no-debugger': 'error', 'no-unreachable': 'error', 'no-dupe-keys': 'error' } },
] // Detectamos problemas básicos.
