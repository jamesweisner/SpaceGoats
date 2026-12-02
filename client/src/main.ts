import { createApp } from 'vue'
import App from './App.vue'
import './style.css'

// Keep buttons from taking focus (and from starting a text selection) on click.
document.addEventListener('mousedown', (e) => {
  if (e.target instanceof Element && e.target.closest('button')) e.preventDefault()
})

createApp(App).mount('#app')
