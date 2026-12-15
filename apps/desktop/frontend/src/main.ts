import { mount } from 'svelte' // Iniciamos la interfaz.
import '@fontsource/ibm-plex-sans/latin-400.css' // Cargamos texto local.
import '@fontsource/ibm-plex-sans/latin-600.css' // Resaltamos títulos.
import '@fontsource/fira-code/latin-400.css' // Mostramos código.
import './style.css' // Aplicamos ambos temas.
import App from './App.svelte' // Cargamos la ventana.
mount(App, { target: document.getElementById('app')! }) // Insertamos la aplicación.
