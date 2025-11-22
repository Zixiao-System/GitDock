import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/Login.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/Register.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    component: () => import('@/views/Layout.vue'),
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        redirect: '/repositories'
      },
      {
        path: 'repositories',
        name: 'Repositories',
        component: () => import('@/views/repositories/RepositoryList.vue')
      },
      {
        path: 'repositories/:id',
        name: 'RepositoryDetail',
        component: () => import('@/views/repositories/RepositoryDetail.vue')
      },
      {
        path: 'issues',
        name: 'Issues',
        component: () => import('@/views/issues/IssueList.vue')
      },
      {
        path: 'issues/:id',
        name: 'IssueDetail',
        component: () => import('@/views/issues/IssueDetail.vue')
      },
      {
        path: 'ci',
        name: 'CI',
        component: () => import('@/views/ci/JobList.vue')
      },
      {
        path: 'ci/jobs/:id',
        name: 'JobDetail',
        component: () => import('@/views/ci/JobDetail.vue')
      },
      {
        path: 'users',
        name: 'Users',
        component: () => import('@/views/users/UserList.vue')
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/users/Profile.vue')
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// Navigation guard
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()

  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    next('/login')
  } else if (!to.meta.requiresAuth && authStore.isAuthenticated) {
    next('/')
  } else {
    next()
  }
})

export default router
