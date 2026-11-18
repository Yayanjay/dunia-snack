import { mount } from 'svelte'
import './app.css'
import App from './App.svelte'

// Register PWA Service Worker
if ('serviceWorker' in navigator && import.meta.env.PROD) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/sw.js').catch((err) => {
      console.log('SW registration failed:', err)
    })
  })
}

const app = mount(App, {
  target: document.getElementById('app'),
})

export default app
