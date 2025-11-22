<template>
  <div class="profile">
    <div class="page-header">
      <h1 class="page-title">个人资料</h1>
      <p class="page-subtitle">管理您的账户信息</p>
    </div>

    <mdui-card class="profile-card">
      <mdui-linear-progress v-if="loading"></mdui-linear-progress>

      <div v-if="!loading && user" class="profile-content">
        <div class="profile-header">
          <mdui-avatar class="profile-avatar">{{ user.username?.charAt(0).toUpperCase() }}</mdui-avatar>
          <div>
            <h2 class="profile-name">{{ user.full_name || user.username }}</h2>
            <p class="profile-username">@{{ user.username }}</p>
          </div>
        </div>

        <mdui-divider class="my-3"></mdui-divider>

        <form @submit.prevent="handleUpdateProfile">
          <mdui-text-field
            v-model="form.full_name"
            label="全名"
            placeholder="请输入全名"
            class="mb-3"
          >
            <mdui-icon slot="icon" name="badge"></mdui-icon>
          </mdui-text-field>

          <mdui-text-field
            v-model="form.email"
            type="email"
            label="邮箱"
            placeholder="请输入邮箱"
            class="mb-3"
          >
            <mdui-icon slot="icon" name="email"></mdui-icon>
          </mdui-text-field>

          <mdui-text-field
            v-model="form.password"
            type="password"
            label="新密码"
            placeholder="留空表示不修改密码"
            toggle-password
            class="mb-3"
          >
            <mdui-icon slot="icon" name="lock"></mdui-icon>
          </mdui-text-field>

          <div class="profile-info">
            <div class="info-item">
              <span class="info-label">用户名</span>
              <span class="info-value">{{ user.username }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">角色</span>
              <mdui-chip v-if="user.is_admin" variant="assist">管理员</mdui-chip>
              <mdui-chip v-else>普通用户</mdui-chip>
            </div>
            <div class="info-item">
              <span class="info-label">注册时间</span>
              <span class="info-value">{{ formatDate(user.created_at) }}</span>
            </div>
          </div>

          <mdui-button
            type="submit"
            variant="filled"
            :loading="updating"
            class="mt-4"
          >
            保存更改
          </mdui-button>
        </form>
      </div>
    </mdui-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { authService } from '@/services'
import { snackbar } from 'mdui'

const authStore = useAuthStore()

const loading = ref(false)
const updating = ref(false)
const user = ref(null)

const form = ref({
  full_name: '',
  email: '',
  password: ''
})

onMounted(async () => {
  await loadProfile()
})

async function loadProfile() {
  loading.value = true
  try {
    user.value = await authService.getCurrentUser()
    form.value.full_name = user.value.full_name || ''
    form.value.email = user.value.email || ''
  } catch (error) {
    console.error('Failed to load profile:', error)
  } finally {
    loading.value = false
  }
}

async function handleUpdateProfile() {
  updating.value = true
  try {
    const updateData = {
      full_name: form.value.full_name,
      email: form.value.email
    }

    if (form.value.password) {
      updateData.password = form.value.password
    }

    await authService.updateProfile(updateData)
    snackbar({ message: '资料更新成功' })
    form.value.password = ''
    await loadProfile()
  } catch (error) {
    console.error('Failed to update profile:', error)
  } finally {
    updating.value = false
  }
}

function formatDate(dateString) {
  if (!dateString) return '未知'
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN')
}
</script>

<style scoped>
.page-header {
  margin-bottom: 24px;
}

.page-title {
  font-size: 32px;
  font-weight: 500;
  margin: 0;
  color: var(--mdui-color-on-surface);
}

.page-subtitle {
  font-size: 14px;
  color: var(--mdui-color-on-surface-variant);
  margin: 4px 0 0;
}

.profile-card {
  max-width: 600px;
}

.profile-content {
  padding: 24px;
}

.profile-header {
  display: flex;
  align-items: center;
  gap: 16px;
}

.profile-avatar {
  width: 72px;
  height: 72px;
  font-size: 32px;
}

.profile-name {
  font-size: 24px;
  font-weight: 500;
  margin: 0;
  color: var(--mdui-color-on-surface);
}

.profile-username {
  font-size: 14px;
  color: var(--mdui-color-on-surface-variant);
  margin: 4px 0 0;
}

.profile-info {
  background: var(--mdui-color-surface-variant);
  border-radius: 8px;
  padding: 16px;
  margin-bottom: 24px;
}

.info-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
}

.info-item:not(:last-child) {
  border-bottom: 1px solid var(--mdui-color-outline-variant);
}

.info-label {
  font-weight: 500;
  color: var(--mdui-color-on-surface);
}

.info-value {
  color: var(--mdui-color-on-surface-variant);
}

.mb-3 {
  margin-bottom: 16px;
}

.my-3 {
  margin: 16px 0;
}

.mt-4 {
  margin-top: 24px;
}
</style>
