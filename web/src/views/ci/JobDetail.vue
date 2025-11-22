<template>
  <div class="job-detail" v-if="job">
    <!-- Job Header -->
    <mdui-card class="job-header-card mb-3">
      <div class="d-flex align-items-center justify-content-between">
        <div>
          <div class="d-flex align-items-center gap-2 mb-2">
            <mdui-icon :name="getStatusIcon(job.status)" :style="{ color: getStatusColor(job.status) }"></mdui-icon>
            <h1 class="job-title">Job #{{ job.id }}</h1>
            <mdui-chip :style="{ backgroundColor: getStatusBgColor(job.status) }">
              {{ getStatusText(job.status) }}
            </mdui-chip>
          </div>
          <div class="job-info">
            <span class="info-item">
              <mdui-icon name="account_tree"></mdui-icon>
              {{ job.ref }}
            </span>
            <span class="info-item">
              <mdui-icon name="commit"></mdui-icon>
              {{ job.commit_sha?.substring(0, 7) }}
            </span>
            <span class="info-item">
              <mdui-icon name="schedule"></mdui-icon>
              {{ formatDate(job.created_at) }}
            </span>
          </div>
        </div>
      </div>
    </mdui-card>

    <!-- Job Logs -->
    <mdui-card>
      <div class="logs-section">
        <div class="d-flex align-items-center justify-content-between mb-3">
          <h3 class="logs-title">执行日志</h3>
          <mdui-button-icon
            icon="refresh"
            @click="loadLogs"
            :disabled="loadingLogs"
          ></mdui-button-icon>
        </div>

        <mdui-linear-progress v-if="loadingLogs" class="mb-3"></mdui-linear-progress>

        <div class="logs-container" v-if="logs">
          <pre class="logs-content">{{ logs }}</pre>
        </div>

        <div v-else class="no-logs">
          暂无日志
        </div>
      </div>
    </mdui-card>
  </div>

  <div v-else class="loading-state">
    <mdui-circular-progress></mdui-circular-progress>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { ciService } from '@/services'

const route = useRoute()

const job = ref(null)
const logs = ref('')
const loadingLogs = ref(false)
let refreshInterval = null

onMounted(async () => {
  await loadJob()
  await loadLogs()

  // Auto-refresh for running jobs
  if (job.value?.status === 'pending' || job.value?.status === 'running') {
    refreshInterval = setInterval(() => {
      loadJob()
      loadLogs()
    }, 5000) // Refresh every 5 seconds
  }
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }
})

async function loadJob() {
  try {
    job.value = await ciService.getJob(route.params.id)

    // Stop refreshing if job is finished
    if (refreshInterval && job.value.status !== 'pending' && job.value.status !== 'running') {
      clearInterval(refreshInterval)
      refreshInterval = null
    }
  } catch (error) {
    console.error('Failed to load job:', error)
  }
}

async function loadLogs() {
  loadingLogs.value = true
  try {
    const data = await ciService.getJobLogs(route.params.id)
    logs.value = data.logs || '暂无日志输出'
  } catch (error) {
    console.error('Failed to load logs:', error)
  } finally {
    loadingLogs.value = false
  }
}

function getStatusIcon(status) {
  const icons = {
    pending: 'schedule',
    running: 'play_circle',
    success: 'check_circle',
    failed: 'cancel',
    canceled: 'stop_circle'
  }
  return icons[status] || 'help'
}

function getStatusText(status) {
  const texts = {
    pending: '等待中',
    running: '运行中',
    success: '成功',
    failed: '失败',
    canceled: '已取消'
  }
  return texts[status] || status
}

function getStatusColor(status) {
  const colors = {
    pending: '#ff9800',
    running: '#2196f3',
    success: '#4caf50',
    failed: '#f44336',
    canceled: '#757575'
  }
  return colors[status] || '#757575'
}

function getStatusBgColor(status) {
  const colors = {
    pending: 'rgba(255, 152, 0, 0.2)',
    running: 'rgba(33, 150, 243, 0.2)',
    success: 'rgba(76, 175, 80, 0.2)',
    failed: 'rgba(244, 67, 54, 0.2)',
    canceled: 'rgba(117, 117, 117, 0.2)'
  }
  return colors[status] || 'rgba(0, 0, 0, 0.1)'
}

function formatDate(dateString) {
  if (!dateString) return '未知'
  const date = new Date(dateString)
  return date.toLocaleString('zh-CN')
}
</script>

<style scoped>
.job-header-card {
  padding: 24px;
}

.job-title {
  font-size: 24px;
  font-weight: 500;
  margin: 0;
}

.job-info {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
}

.info-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
  color: var(--mdui-color-on-surface-variant);
}

.info-item mdui-icon {
  font-size: 16px;
}

.logs-section {
  padding: 24px;
}

.logs-title {
  margin: 0;
  font-size: 18px;
  font-weight: 500;
}

.logs-container {
  background: #1e1e1e;
  border-radius: 8px;
  padding: 16px;
  overflow-x: auto;
}

.logs-content {
  margin: 0;
  color: #d4d4d4;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-wrap: break-word;
}

.no-logs {
  text-align: center;
  padding: 48px 24px;
  color: var(--mdui-color-on-surface-variant);
}

.loading-state {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
}

.d-flex {
  display: flex;
}

.align-items-center {
  align-items: center;
}

.justify-content-between {
  justify-content: space-between;
}

.gap-2 {
  gap: 8px;
}

.mb-2 {
  margin-bottom: 8px;
}

.mb-3 {
  margin-bottom: 16px;
}
</style>
