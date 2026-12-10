import { createPinia } from 'pinia'
import { createApp } from 'vue'
import App from './App.vue'
import { whenWhoNeeded } from './api/client'
import { router } from './app/router'
import { usePeople } from './stores/people'
import './styles/base.css'

const app = createApp(App)
app.use(createPinia())
app.use(router)

// When the server says the picked person isn't valid (removed meanwhile), ask again.
whenWhoNeeded(() => {
  const people = usePeople()
  people.pick(null)
  people.load().catch(() => {})
})

app.mount('#app')
