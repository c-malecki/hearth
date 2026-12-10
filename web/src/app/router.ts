// Hearth's three surfaces, each with its own frame:
//   /          the app (adults and kids): places, floor plan, items, Ask
//   /console   the master console: the live house, direct controls, the device lab
//   /virtual   the virtual house: mock hardware that obeys the hub like real nodes will
// Pages load on first visit (code splitting).
import { createRouter, createWebHistory } from 'vue-router'

declare module 'vue-router' {
  interface RouteMeta {
    /** The page's title. */
    title?: string
    /** A device screen, not a person's: no "who's using this?" picker. */
    device?: boolean
  }
}

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: () => import('./AppShell.vue'),
      children: [
        { path: '', component: () => import('@/features/home/HomePage.vue'), meta: { title: 'Home' } },
        { path: 'places', component: () => import('@/features/places/PlacesPage.vue'), meta: { title: 'Places' } },
        {
          path: 'places/:id(\\d+)',
          component: () => import('@/features/places/PlacesPage.vue'),
          meta: { title: 'Places' },
        },
        { path: 'people', component: () => import('@/features/people/PeoplePage.vue'), meta: { title: 'People' } },
      ],
    },
    {
      path: '/console',
      component: () => import('@/features/console/ConsoleShell.vue'),
      children: [
        {
          path: '',
          component: () => import('@/features/console/ConsoleHome.vue'),
          meta: { title: 'Console' },
        },
      ],
    },
    {
      path: '/virtual',
      component: () => import('@/features/virtual/VirtualPage.vue'),
      meta: { title: 'Virtual house', device: true },
    },
    { path: '/:rest(.*)*', component: () => import('@/features/home/NotFound.vue'), meta: { title: 'Not found' } },
  ],
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} · Hearth` : 'Hearth'
})
