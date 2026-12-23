import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './style.css'
import App from './App.vue'
import router from './router'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)
app.use(router)

const dismissSplash = () => {
  const splash = document.getElementById('quibble-splash')
  if (!splash || splash.classList.contains('is-hidden')) return
  splash.classList.add('is-hidden')
  window.setTimeout(() => {
    splash.remove()
  }, 280)
}

router.isReady().then(() => {
  app.mount('#app')
  requestAnimationFrame(() => {
    window.setTimeout(dismissSplash, 120)
  })
})

// Safety fallback so splash never blocks the app
window.setTimeout(dismissSplash, 4000)

// Register Service Worker for PWA installability on Chrome / Android / Desktop
if ('serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/sw.js', { scope: '/' }).catch(() => {})
  })
}
