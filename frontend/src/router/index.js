import { createRouter, createWebHistory } from 'vue-router'
import { isLoggedIn } from '@/utils/cookie'

const routes = [
  {
    path: '/',
    name: 'login',
    component: () => import('@/views/LoginView.vue')
  },
  {
    path: '/userhome',
    name: 'userhome',
    component: () => import('@/views/UserHomeView.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 等价于旧 web/handlers.go 里的服务端 302：
//   已登录访问 /        -> /userhome
//   未登录访问 /userhome -> /
router.beforeEach((to) => {
  const authed = isLoggedIn()

  if (to.meta.requiresAuth && !authed) {
    return { path: '/' }
  }
  if (to.path === '/' && authed) {
    return { path: '/userhome' }
  }
  return true
})

export default router
