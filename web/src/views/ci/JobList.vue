<template>
  <div class="ci-jobs">
    <!-- Header -->
    <div class="page-header">
      <div class="d-flex align-items-center justify-content-between">
        <div>
          <h1 class="page-title">CI/CD</h1>
          <p class="page-subtitle">持续集成和部署管道</p>
        </div>
        <mdui-button variant="filled" icon="play_arrow" @click="showCreateDialog = true">
          运行任务
        </mdui-button>
      </div>
    </div>

    <!-- Repository Filter -->
    <mdui-card class="mb-3 p-2">
      <mdui-select
        v-model="selectedRepoId"
        label="选择仓库"
        @change="loadJobs"
      >
        <mdui-menu-item v-for="repo in repositories" :key="repo.id" :value="repo.id">
          {{ repo.name }}
        </mdui-menu-item>
      </mdui-select>
    </mdui-card>

    <!-- Jobs List -->
    <mdui-linear-progress v-if="loading"></mdui-linear-progress>

    <div v-if="!loading && jobs.length === 0" class="empty-state">
      <mdui-icon name="build" style="font-size: 64px; color: var(--mdui-color-on-surface-variant);"></mdui-icon>
      <h3>还没有CI任务</h3>
      <p>创建您的第一个CI/CD任务</p>
      <mdui-button variant="filled" icon="play_arrow" @click="showCreateDialog = true">
        运行任务
      </mdui-button>
    </div>

    <mdui-list v-else>
      <mdui-list-item
        v-for="job in jobs"
        :key="job.id"
        @click="goToJob(job.id)"
        clickable
      >
        <div class="job-content">
          <div class="job-header">
            <div class="d-flex align-items-center gap-2">
              <mdui-icon :name="getStatusIcon(job.status)" :style="{ color: getStatusColor(job.status) }"></mdui-icon>
              <h3 class="job-title">#{{ job.id }} - {{ job.ref }}</h3>
            </div>
            <mdui-chip :style="{ backgroundColor: getStatusBgColor(job.status) }">
              {{ getStatusText(job.status) }}
            </mdui-chip>
          </div>

          <div class="job-meta">
            <span class="meta-item">
              <mdui-icon name="commit"></mdui-icon>
              {{ job.commit_sha?.substring(0, 7) }}
            </span>
            <span class="meta-item">
              <mdui-icon name="schedule"></mdui-icon>
              {{ formatDate(job.created_at) }}
            </span>
            <span class="meta-item" v-if="job.finished_at">
              <mdui-icon name="timer"></mdui-icon>
              {{ calculateDuration(job.created_at, job.finished_at) }}
            </span>
          </div>
        </div>
      </mdui-list-item>
    </mdui-list>

    <!-- Create Job Dialog -->
    <mdui-dialog
      :open="showCreateDialog"
      @closed="showCreateDialog = false"
      headline="运行CI/CD任务"
    >
      <form @submit.prevent="handleCreateJob">
        <mdui-select
          v-model="newJob.repository_id"
          label="选择仓库"
          required
          class="mb-3"
        >
          <mdui-menu-item v-for="repo in repositories" :key="repo.id" :value="repo.id">
            {{ repo.name }}
          </mdui-menu-item>
        </mdui-select>

        <mdui-text-field
          v-model="newJob.ref"
          label="分支/标签"
          placeholder="main"
          required
          class="mb-3"
        ></mdui-text-field>

        <mdui-text-field
          v-model="newJob.commit_sha"
          label="Commit SHA"
          placeholder="abc123def456..."
          required
          class="mb-3"
        ></mdui-text-field>

        <mdui-text-field
          v-model="newJob.config"
          label="CI配置"
          placeholder="steps:&#10;  - run: npm install&#10;  - run: npm test"
          rows="6"
          required
          class="mb-3"
        ></mdui-text-field>

        <div slot="action">
          <mdui-button variant="text" @click="showCreateDialog = false">取消</mdui-button>
          <mdui-button type="submit" variant="filled" :loading="creating">运行</mdui-button>
        </div>
      </form>
    </mdui-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useRepositoryStore } from '@/stores/repository'
import { ciService } from '@/services'
import { snackbar } from 'mdui'

const router = useRouter()
const repoStore = useRepositoryStore()

const loading = ref(false)
const creating = ref(false)
const showCreateDialog = ref(false)
const jobs = ref([])
const repositories = ref([])
const selectedRepoId = ref(null)

const newJob = ref({
  repository_id: null,
  ref: 'main',
  commit_sha: '',
  config: 'steps:\n  - run: npm install\n  - run: npm test'
})

onMounted(async () => {
  await repoStore.fetchRepositories()
  repositories.value = repoStore.repositories
  if (repositories.value.length > 0) {
    selectedRepoId.value = repositories.value[0].id
    loadJobs()
  }
})

async function loadJobs() {
  if (!selectedRepoId.value) return

  loading.value = true
  try {
    jobs.value = await ciService.listJobs(selectedRepoId.value)
  } catch (error) {
    console.error('Failed to load jobs:', error)
  } finally {
    loading.value = false
  }
}

async function handleCreateJob() {
  creating.value = true
  try {
    await ciService.createJob(newJob.value)
    snackbar({ message: 'CI任务已创建' })
    showCreateDialog.value = false
    resetForm()
    if (newJob.value.repository_id === selectedRepoId.value) {
      loadJobs()
    }
  } catch (error) {
    console.error('Failed to create job:', error)
  } finally {
    creating.value = false
  }
}

function goToJob(id) {
  router.push(`/ci/jobs/${id}`)
}

function resetForm() {
  newJob.value = {
    repository_id: null,
    ref: 'main',
    commit_sha: '',
    config: 'steps:\n  - run: npm install\n  - run: npm test'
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

function calculateDuration(start, end) {
  if (!start || !end) return '-'
  const diff = new Date(end) - new Date(start)
  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  if (minutes > 0) {
    return `${minutes}分${seconds % 60}秒`
  }
  return `${seconds}秒`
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

.empty-state p {
  color: var(--mdui-color-on-surface-variant);
  margin-bottom: 24px;
}

.job-content {
  width: 100%;
}

.job-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.job-title {
  font-size: 16px;
  font-weight: 500;
  margin: 0;
  color: var(--mdui-color-on-surface);
}

.job-meta {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: var(--mdui-color-on-surface-variant);
}

.meta-item mdui-icon {
  font-size: 16px;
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

.mb-3 {
  margin-bottom: 16px;
}

.p-2 {
  padding: 16px;
}
</style>
