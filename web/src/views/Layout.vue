<template>
  <mdui-layout class="main-layout">
    <!-- Top App Bar -->
    <mdui-top-app-bar>
      <mdui-button-icon icon="menu" @click="toggleDrawer"></mdui-button-icon>
      <mdui-top-app-bar-title>GitDock</mdui-top-app-bar-title>
      <div style="flex-grow: 1"></div>

      <!-- Theme Toggle -->
      <mdui-button-icon
        :icon="isDark ? 'light_mode' : 'dark_mode'"
        @click="toggleTheme"
      ></mdui-button-icon>

      <!-- User Menu -->
      <mdui-dropdown>
        <mdui-button-icon slot="trigger" :icon="userStore.user?.avatar || 'account_circle'"></mdui-button-icon>
        <mdui-menu>
          <mdui-menu-item @click="$router.push('/profile')">
            <mdui-icon slot="icon" name="person"></mdui-icon>
            个人资料
          </mdui-menu-item>
          <mdui-divider></mdui-divider>
          <mdui-menu-item @click="handleLogout">
            <mdui-icon slot="icon" name="logout"></mdui-icon>
            退出登录
          </mdui-menu-item>
        </mdui-menu>
      </mdui-dropdown>
    </mdui-top-app-bar>

    <!-- Navigation Drawer -->
    <mdui-navigation-drawer
      ref="drawerRef"
      :close-on-overlay-click="true"
    >
      <mdui-list>
        <mdui-list-item
          v-for="item in menuItems"
          :key="item.path"
          :active="$route.path.startsWith(item.path)"
          @click="navigateTo(item.path)"
        >
          <mdui-icon slot="icon" :name="item.icon"></mdui-icon>
          {{ item.title }}
        </mdui-list-item>
      </mdui-list>
    </mdui-navigation-drawer>

    <!-- Main Content -->
    <mdui-layout-main class="content-main">
      <div class="container">
        <router-view></router-view>
      </div>
    </mdui-layout-main>
  </mdui-layout>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { setTheme } from 'mdui'

const router = useRouter()
const userStore = useAuthStore()
const drawerRef = ref(null)
const isDark = ref(false)

const menuItems = [
  { path: '/repositories', title: '仓库', icon: 'folder' },
  { path: '/issues', title: 'Issue', icon: 'bug_report' },
  { path: '/ci', title: 'CI/CD', icon: 'build' },
  { path: '/users', title: '用户', icon: 'group' }
]

function toggleDrawer() {
  if (drawerRef.value) {
    drawerRef.value.open = !drawerRef.value.open
  }
}

function navigateTo(path) {
  router.push(path)
  if (drawerRef.value) {
    drawerRef.value.open = false
  }
}

function toggleTheme() {
  isDark.value = !isDark.value
  setTheme(isDark.value ? 'dark' : 'light')
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}

function handleLogout() {
  userStore.logout()
}

onMounted(() => {
  const savedTheme = localStorage.getItem('theme')
  if (savedTheme) {
    isDark.value = savedTheme === 'dark'
    setTheme(savedTheme)
  }
})
</script>

<style scoped>
.main-layout {
  height: 100vh;
}

.content-main {
  background-color: var(--mdui-color-surface-variant);
  overflow-y: auto;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 24px;
}
</style>
