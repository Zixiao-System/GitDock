import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authService } from '@/services'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || null)
  const user = ref(null)

  const isAuthenticated = computed(() => !!token.value)

  async function login(username, password) {
    const response = await authService.login(username, password)
    token.value = response.token
    user.value = response.user
    localStorage.setItem('token', response.token)
  }

  async function register(data) {
    const response = await authService.register(data)
    token.value = response.token
    user.value = response.user
    localStorage.setItem('token', response.token)
  }

  async function checkAuth() {
    if (token.value) {
      try {
        user.value = await authService.getCurrentUser()
      } catch (error) {
        logout()
      }
    }
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('token')
    window.location.href = '/login'
  }

  return {
    token,
    user,
    isAuthenticated,
    login,
    register,
    checkAuth,
    logout
  }
})
