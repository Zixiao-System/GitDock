<template>
  <div class="user-list">
    <!-- Header -->
    <div class="page-header">
      <h1 class="page-title">用户管理</h1>
      <p class="page-subtitle">查看和管理系统用户</p>
    </div>

    <!-- Users List -->
    <mdui-linear-progress v-if="loading"></mdui-linear-progress>

    <div v-if="!loading && users.length === 0" class="empty-state">
      <mdui-icon name="group" style="font-size: 64px; color: var(--mdui-color-on-surface-variant);"></mdui-icon>
      <h3>还没有用户</h3>
    </div>

    <div v-else class="users-grid">
      <mdui-card
        v-for="user in users"
        :key="user.id"
        class="user-card"
      >
        <div class="user-card-content">
          <mdui-avatar class="user-avatar">{{ user.username?.charAt(0).toUpperCase() }}</mdui-avatar>
          <div class="user-info">
            <h3 class="user-name">{{ user.full_name || user.username }}</h3>
            <p class="user-email">{{ user.email }}</p>
            <div class="user-meta">
              <mdui-chip v-if="user.is_admin" variant="assist">管理员</mdui-chip>
              <span class="meta-text">@{{ user.username }}</span>
            </div>
          </div>
        </div>
      </mdui-card>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { userService } from '@/services'

const loading = ref(false)
const users = ref([])

onMounted(() => {
  loadUsers()
})

async function loadUsers() {
  loading.value = true
  try {
    users.value = await userService.list()
  } catch (error) {
    console.error('Failed to load users:', error)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.page-header {
  margin-bottom: 32px;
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

.empty-state {
  text-align: center;
  padding: 64px 24px;
  background: var(--mdui-color-surface);
  border-radius: 12px;
}

.empty-state h3 {
  margin: 16px 0 8px;
  color: var(--mdui-color-on-surface);
}

.users-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}

.user-card {
  padding: 20px;
}

.user-card-content {
  display: flex;
  align-items: center;
  gap: 16px;
}

.user-avatar {
  width: 56px;
  height: 56px;
  font-size: 24px;
}

.user-info {
  flex-grow: 1;
}

.user-name {
  font-size: 18px;
  font-weight: 500;
  margin: 0 0 4px;
  color: var(--mdui-color-on-surface);
}

.user-email {
  font-size: 14px;
  color: var(--mdui-color-on-surface-variant);
  margin: 0 0 8px;
}

.user-meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.meta-text {
  font-size: 13px;
  color: var(--mdui-color-on-surface-variant);
}
</style>
