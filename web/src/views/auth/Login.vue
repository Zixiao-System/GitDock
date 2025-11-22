<template>
  <div class="auth-page">
    <mdui-card class="auth-card">
      <div class="logo-section">
        <mdui-icon name="source" style="font-size: 48px; color: var(--mdui-color-primary);"></mdui-icon>
        <h1>GitDock</h1>
        <p class="subtitle">轻量级Git仓库管理平台</p>
      </div>

      <form @submit.prevent="handleLogin">
        <mdui-text-field
          v-model="form.username"
          label="用户名"
          placeholder="请输入用户名"
          required
          :disabled="loading"
        >
          <mdui-icon slot="icon" name="person"></mdui-icon>
        </mdui-text-field>

        <mdui-text-field
          v-model="form.password"
          type="password"
          label="密码"
          placeholder="请输入密码"
          toggle-password
          required
          :disabled="loading"
          class="mt-3"
        >
          <mdui-icon slot="icon" name="lock"></mdui-icon>
        </mdui-text-field>

        <mdui-button
          type="submit"
          variant="filled"
          full-width
          :loading="loading"
          class="mt-4"
        >
          登录
        </mdui-button>
      </form>

      <div class="footer-links">
        <mdui-button variant="text" @click="$router.push('/register')">
          还没有账号？立即注册
        </mdui-button>
      </div>
    </mdui-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { snackbar } from 'mdui'

const router = useRouter()
const authStore = useAuthStore()

const loading = ref(false)
const form = ref({
  username: '',
  password: ''
})

async function handleLogin() {
  loading.value = true
  try {
    await authStore.login(form.value.username, form.value.password)
    snackbar({ message: '登录成功' })
    router.push('/')
  } catch (error) {
    console.error('Login failed:', error)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, var(--mdui-color-primary-container) 0%, var(--mdui-color-secondary-container) 100%);
  padding: 24px;
}

.auth-card {
  width: 100%;
  max-width: 400px;
  padding: 32px;
}

.logo-section {
  text-align: center;
  margin-bottom: 32px;
}

.logo-section h1 {
  margin: 16px 0 8px;
  font-size: 32px;
  font-weight: 500;
  color: var(--mdui-color-on-surface);
}

.subtitle {
  color: var(--mdui-color-on-surface-variant);
  font-size: 14px;
  margin: 0;
}

.footer-links {
  margin-top: 24px;
  text-align: center;
}

.mt-3 {
  margin-top: 16px;
}

.mt-4 {
  margin-top: 24px;
}
</style>
