// Hearth's surfaces, each with its own frame:
//   /admin     the admin dashboard (PC or laptop, signed in): the house, people, activity; items,
//              Ask, the floor plan, the live house and devices join it in M3–M5
//   /virtual   the virtual house: mock hardware that obeys the hub like real nodes will
//   /          a landing page for now; the client apps (kids, phones) arrive with quests in cut 2
// Pages load on first visit (code splitting).
import { createRouter, createWebHistory } from 'vue-router'
import { useSession } from '@/stores/session'

declare module 'vue-router' {
  interface RouteMeta {
    /** The page's title. */
    title?: string
    /** A client-app page that acts for a picked person: shows the "who's using this?" picker. */
    client?: boolean
    /** A dashboard page: needs an admin signed in. */
    admin?: boolean
  }
}

const housePage = () => import('@/features/house/HousePage.vue')

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: () => import('@/features/home/HomePage.vue'), meta: { title: 'Hearth' } },
    { path: '/admin/sign-in', component: () => import('@/admin/SignInPage.vue'), meta: { title: 'Sign in' } },
    {
      path: '/admin',
      component: () => import('@/admin/AdminShell.vue'),
      meta: { admin: true },
      children: [
        { path: '', redirect: '/admin/house' },
        { path: 'house', component: housePage, meta: { title: 'House' } },
        { path: 'house/:id(\\d+)', component: housePage, meta: { title: 'House' } },
        {
          path: 'house/:id(\\d+)/plan',
          component: () => import('@/features/plan/PlanEditorPage.vue'),
          meta: { title: 'Floor plan' },
        },
        { path: 'people', component: () => import('@/admin/PeoplePage.vue'), meta: { title: 'People' } },
        { path: 'devices', component: () => import('@/admin/DevicesPage.vue'), meta: { title: 'Devices' } },
        { path: 'activity', component: () => import('@/admin/ActivityPage.vue'), meta: { title: 'Activity' } },
      ],
    },
    {
      path: '/virtual',
      component: () => import('@/device/VirtualPage.vue'),
      meta: { title: 'Virtual house' },
    },
    // Where things were before the dashboard.
    { path: '/places', redirect: '/admin/house' },
    { path: '/places/:id(\\d+)', redirect: (to) => `/admin/house/${to.params.id}` },
    { path: '/people', redirect: '/admin/people' },
    { path: '/console', redirect: '/admin/activity' },
    { path: '/:rest(.*)*', component: () => import('@/features/home/NotFound.vue'), meta: { title: 'Not found' } },
  ],
})

// Dashboard pages need an admin signed in; the sign-in page sends signed-in admins on.
router.beforeEach(async (to) => {
  const session = useSession()
  if (to.matched.some((r) => r.meta.admin)) {
    const admin = await session.check().catch(() => null)
    if (!admin) return { path: '/admin/sign-in', query: to.fullPath === '/admin/house' ? {} : { next: to.fullPath } }
  } else if (to.path === '/admin/sign-in') {
    if (await session.check().catch(() => null)) return typeof to.query.next === 'string' ? to.query.next : '/admin'
  }
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} · Hearth` : 'Hearth'
})
