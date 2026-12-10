import { createPinia } from 'pinia'
import { createApp } from 'vue'
import App from './App.vue'
import { whenSignInNeeded, whenWhoNeeded } from './api/client'
import { router } from './app/router'
import { usePeople } from './stores/people'
import { useSession } from './stores/session'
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

// When the dashboard's session ran out (or was ended elsewhere), sign in again and come back.
whenSignInNeeded(() => {
  useSession().expired()
  const here = router.currentRoute.value
  if (here.matched.some((r) => r.meta.admin)) router.replace({ path: '/admin/sign-in', query: { next: here.fullPath } })
})

app.mount('#app')
