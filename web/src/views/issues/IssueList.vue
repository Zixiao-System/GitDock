<template>
  <div class="issue-list">
    <!-- Header -->
    <div class="page-header">
      <div class="d-flex align-items-center justify-content-between">
        <div>
          <h1 class="page-title">Issue</h1>
          <p class="page-subtitle">问题跟踪和任务管理</p>
        </div>
        <mdui-button variant="filled" icon="add" @click="showCreateDialog = true">
          新建Issue
        </mdui-button>
      </div>
    </div>

    <!-- Repository Filter -->
    <mdui-card class="mb-3 p-2">
      <mdui-select
        v-model="selectedRepoId"
        label="选择仓库"
        @change="loadIssues"
      >
        <mdui-menu-item v-for="repo in repositories" :key="repo.id" :value="repo.id">
          {{ repo.name }}
        </mdui-menu-item>
      </mdui-select>
    </mdui-card>

    <!-- Issue List -->
    <mdui-linear-progress v-if="loading"></mdui-linear-progress>

    <div v-if="!loading && issues.length === 0" class="empty-state">
      <mdui-icon name="task_alt" style="font-size: 64px; color: var(--mdui-color-on-surface-variant);"></mdui-icon>
      <h3>还没有Issue</h3>
      <p>创建您的第一个Issue</p>
      <mdui-button variant="filled" icon="add" @click="showCreateDialog = true">
        新建Issue
      </mdui-button>
    </div>

    <mdui-list v-else>
      <mdui-list-item
        v-for="issue in issues"
        :key="issue.id"
        @click="goToIssue(issue.id)"
        clickable
      >
        <div class="issue-content">
          <div class="issue-header">
            <div class="d-flex align-items-center gap-2">
              <mdui-icon :name="getStatusIcon(issue.status)" :style="{ color: getStatusColor(issue.status) }"></mdui-icon>
              <h3 class="issue-title">{{ issue.title }}</h3>
            </div>
            <mdui-chip :style="{ backgroundColor: getPriorityColor(issue.priority) }">
              {{ getPriorityText(issue.priority) }}
            </mdui-chip>
          </div>

          <p class="issue-description">{{ truncate(issue.description, 100) }}</p>

          <div class="issue-meta">
            <mdui-chip v-for="label in (issue.labels || [])" :key="label" variant="assist">
              {{ label }}
            </mdui-chip>
            <span class="meta-text">
              #{{ issue.id }} · {{ issue.author }} · {{ formatDate(issue.created_at) }}
            </span>
          </div>
        </div>
      </mdui-list-item>
    </mdui-list>

    <!-- Create Issue Dialog -->
    <mdui-dialog
      :open="showCreateDialog"
      @closed="showCreateDialog = false"
      headline="新建Issue"
      class="create-dialog"
    >
      <form @submit.prevent="handleCreateIssue">
        <mdui-select
          v-model="newIssue.repository_id"
          label="选择仓库"
          required
          class="mb-3"
        >
          <mdui-menu-item v-for="repo in repositories" :key="repo.id" :value="repo.id">
            {{ repo.name }}
          </mdui-menu-item>
        </mdui-select>

        <mdui-text-field
          v-model="newIssue.title"
          label="标题"
          placeholder="请输入Issue标题"
          required
          class="mb-3"
        ></mdui-text-field>

        <mdui-text-field
          v-model="newIssue.description"
          label="描述"
          placeholder="详细描述问题..."
          rows="5"
          required
          class="mb-3"
        ></mdui-text-field>

        <mdui-select
          v-model="newIssue.priority"
          label="优先级"
          required
          class="mb-3"
        >
          <mdui-menu-item value="low">低</mdui-menu-item>
          <mdui-menu-item value="medium">中</mdui-menu-item>
          <mdui-menu-item value="high">高</mdui-menu-item>
          <mdui-menu-item value="critical">紧急</mdui-menu-item>
        </mdui-select>

        <mdui-text-field
          v-model="labelsInput"
          label="标签"
          placeholder="bug, feature (逗号分隔)"
          class="mb-3"
        ></mdui-text-field>

        <div slot="action">
          <mdui-button variant="text" @click="showCreateDialog = false">取消</mdui-button>
          <mdui-button type="submit" variant="filled" :loading="creating">创建</mdui-button>
        </div>
      </form>
    </mdui-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useRepositoryStore } from '@/stores/repository'
import { issueService } from '@/services'
import { snackbar } from 'mdui'

const router = useRouter()
const repoStore = useRepositoryStore()

const loading = ref(false)
const creating = ref(false)
const showCreateDialog = ref(false)
const issues = ref([])
const repositories = ref([])
const selectedRepoId = ref(null)
const labelsInput = ref('')

const newIssue = ref({
  repository_id: null,
  title: '',
  description: '',
  priority: 'medium',
  labels: []
})

onMounted(async () => {
  await repoStore.fetchRepositories()
  repositories.value = repoStore.repositories
  if (repositories.value.length > 0) {
    selectedRepoId.value = repositories.value[0].id
    loadIssues()
  }
})

async function loadIssues() {
  if (!selectedRepoId.value) return

  loading.value = true
  try {
    issues.value = await issueService.list(selectedRepoId.value)
  } catch (error) {
    console.error('Failed to load issues:', error)
  } finally {
    loading.value = false
  }
}

async function handleCreateIssue() {
  creating.value = true
  try {
    const labels = labelsInput.value
      .split(',')
      .map(l => l.trim())
      .filter(l => l)

    await issueService.create({
      ...newIssue.value,
      labels
    })

    snackbar({ message: 'Issue创建成功' })
    showCreateDialog.value = false
    resetForm()
    if (newIssue.value.repository_id === selectedRepoId.value) {
      loadIssues()
    }
  } catch (error) {
    console.error('Failed to create issue:', error)
  } finally {
    creating.value = false
  }
}

function goToIssue(id) {
  router.push(`/issues/${id}`)
}

function resetForm() {
  newIssue.value = {
    repository_id: null,
    title: '',
    description: '',
    priority: 'medium',
    labels: []
  }
  labelsInput.value = ''
}

function getStatusIcon(status) {
  const icons = {
    open: 'error',
    in_progress: 'schedule',
    closed: 'check_circle'
  }
  return icons[status] || 'help'
}

function getStatusColor(status) {
  const colors = {
    open: '#e91e63',
    in_progress: '#ff9800',
    closed: '#4caf50'
  }
  return colors[status] || '#757575'
}

function getPriorityText(priority) {
  const texts = {
    low: '低',
    medium: '中',
    high: '高',
    critical: '紧急'
  }
  return texts[priority] || priority
}

function getPriorityColor(priority) {
  const colors = {
    low: 'rgba(76, 175, 80, 0.2)',
    medium: 'rgba(255, 152, 0, 0.2)',
    high: 'rgba(255, 87, 34, 0.2)',
    critical: 'rgba(244, 67, 54, 0.2)'
  }
  return colors[priority] || 'rgba(0, 0, 0, 0.1)'
}

function truncate(str, length) {
  if (!str) return ''
  return str.length > length ? str.substring(0, length) + '...' : str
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

.issue-content {
  width: 100%;
}

.issue-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.issue-title {
  font-size: 16px;
  font-weight: 500;
  margin: 0;
  color: var(--mdui-color-on-surface);
}

.issue-description {
  color: var(--mdui-color-on-surface-variant);
  font-size: 14px;
  margin: 0 0 12px;
}

.issue-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.meta-text {
  font-size: 12px;
  color: var(--mdui-color-on-surface-variant);
}

.create-dialog form {
  padding: 16px 0;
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
