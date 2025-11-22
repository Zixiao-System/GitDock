<template>
  <div class="issue-detail" v-if="issue">
    <!-- Issue Header -->
    <mdui-card class="issue-header-card mb-3">
      <div class="d-flex align-items-start justify-content-between">
        <div class="flex-grow">
          <div class="d-flex align-items-center gap-2 mb-2">
            <mdui-icon :name="getStatusIcon(issue.status)" :style="{ color: getStatusColor(issue.status) }"></mdui-icon>
            <h1 class="issue-title">{{ issue.title }}</h1>
          </div>
          <div class="d-flex align-items-center gap-2">
            <span class="issue-number">#{{ issue.id }}</span>
            <mdui-chip :style="{ backgroundColor: getPriorityColor(issue.priority) }">
              {{ getPriorityText(issue.priority) }}
            </mdui-chip>
            <mdui-chip variant="assist">{{ getStatusText(issue.status) }}</mdui-chip>
          </div>
        </div>
        <mdui-dropdown>
          <mdui-button-icon slot="trigger" icon="more_vert"></mdui-button-icon>
          <mdui-menu>
            <mdui-menu-item @click="showEditDialog = true">
              <mdui-icon slot="icon" name="edit"></mdui-icon>
              编辑
            </mdui-menu-item>
            <mdui-menu-item @click="deleteIssue">
              <mdui-icon slot="icon" name="delete"></mdui-icon>
              删除
            </mdui-menu-item>
          </mdui-menu>
        </mdui-dropdown>
      </div>
    </mdui-card>

    <!-- Issue Details -->
    <mdui-card class="mb-3">
      <div class="issue-body">
        <div class="issue-meta mb-3">
          <mdui-avatar>{{ issue.author?.charAt(0).toUpperCase() }}</mdui-avatar>
          <div>
            <div class="author-name">{{ issue.author }}</div>
            <div class="created-date">创建于 {{ formatDate(issue.created_at) }}</div>
          </div>
        </div>
        <div class="issue-description">
          {{ issue.description }}
        </div>
        <div class="issue-labels mt-3" v-if="issue.labels && issue.labels.length > 0">
          <mdui-chip v-for="label in issue.labels" :key="label" variant="assist">
            {{ label }}
          </mdui-chip>
        </div>
      </div>
    </mdui-card>

    <!-- Comments -->
    <mdui-card>
      <div class="comments-section">
        <h3 class="comments-title">评论 ({{ comments.length }})</h3>

        <mdui-linear-progress v-if="loadingComments" class="mb-3"></mdui-linear-progress>

        <div v-if="comments.length === 0 && !loadingComments" class="no-comments">
          暂无评论
        </div>

        <div v-for="comment in comments" :key="comment.id" class="comment-item">
          <mdui-avatar>{{ comment.author?.charAt(0).toUpperCase() }}</mdui-avatar>
          <div class="comment-content">
            <div class="comment-header">
              <strong>{{ comment.author }}</strong>
              <span class="comment-date">{{ formatDate(comment.created_at) }}</span>
            </div>
            <div class="comment-body">
              {{ comment.content }}
            </div>
          </div>
        </div>

        <!-- Add Comment -->
        <div class="add-comment mt-3">
          <mdui-text-field
            v-model="newComment"
            label="添加评论"
            placeholder="写下您的评论..."
            rows="3"
          ></mdui-text-field>
          <mdui-button
            variant="filled"
            @click="handleAddComment"
            :loading="addingComment"
            class="mt-2"
          >
            发表评论
          </mdui-button>
        </div>
      </div>
    </mdui-card>

    <!-- Edit Dialog -->
    <mdui-dialog
      :open="showEditDialog"
      @closed="showEditDialog = false"
      headline="编辑Issue"
    >
      <form @submit.prevent="handleUpdateIssue">
        <mdui-text-field
          v-model="editForm.title"
          label="标题"
          required
          class="mb-3"
        ></mdui-text-field>

        <mdui-text-field
          v-model="editForm.description"
          label="描述"
          rows="5"
          required
          class="mb-3"
        ></mdui-text-field>

        <mdui-select
          v-model="editForm.status"
          label="状态"
          required
          class="mb-3"
        >
          <mdui-menu-item value="open">开放</mdui-menu-item>
          <mdui-menu-item value="in_progress">进行中</mdui-menu-item>
          <mdui-menu-item value="closed">已关闭</mdui-menu-item>
        </mdui-select>

        <mdui-select
          v-model="editForm.priority"
          label="优先级"
          required
          class="mb-3"
        >
          <mdui-menu-item value="low">低</mdui-menu-item>
          <mdui-menu-item value="medium">中</mdui-menu-item>
          <mdui-menu-item value="high">高</mdui-menu-item>
          <mdui-menu-item value="critical">紧急</mdui-menu-item>
        </mdui-select>

        <div slot="action">
          <mdui-button variant="text" @click="showEditDialog = false">取消</mdui-button>
          <mdui-button type="submit" variant="filled" :loading="updating">保存</mdui-button>
        </div>
      </form>
    </mdui-dialog>
  </div>

  <div v-else class="loading-state">
    <mdui-circular-progress></mdui-circular-progress>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { issueService } from '@/services'
import { snackbar, confirm } from 'mdui'

const route = useRoute()
const router = useRouter()

const issue = ref(null)
const comments = ref([])
const loadingComments = ref(false)
const showEditDialog = ref(false)
const updating = ref(false)
const newComment = ref('')
const addingComment = ref(false)

const editForm = ref({
  title: '',
  description: '',
  status: '',
  priority: ''
})

onMounted(async () => {
  await loadIssue()
  await loadComments()
})

async function loadIssue() {
  try {
    issue.value = await issueService.get(route.params.id)
    editForm.value = {
      title: issue.value.title,
      description: issue.value.description,
      status: issue.value.status,
      priority: issue.value.priority
    }
  } catch (error) {
    console.error('Failed to load issue:', error)
  }
}

async function loadComments() {
  loadingComments.value = true
  try {
    comments.value = await issueService.getComments(route.params.id)
  } catch (error) {
    console.error('Failed to load comments:', error)
  } finally {
    loadingComments.value = false
  }
}

async function handleUpdateIssue() {
  updating.value = true
  try {
    await issueService.update(route.params.id, editForm.value)
    snackbar({ message: 'Issue更新成功' })
    showEditDialog.value = false
    await loadIssue()
  } catch (error) {
    console.error('Failed to update issue:', error)
  } finally {
    updating.value = false
  }
}

async function handleAddComment() {
  if (!newComment.value.trim()) return

  addingComment.value = true
  try {
    await issueService.createComment(route.params.id, { content: newComment.value })
    snackbar({ message: '评论发表成功' })
    newComment.value = ''
    await loadComments()
  } catch (error) {
    console.error('Failed to add comment:', error)
  } finally {
    addingComment.value = false
  }
}

async function deleteIssue() {
  const result = await confirm({
    headline: '确认删除',
    description: '确定要删除这个Issue吗？此操作不可恢复。',
    confirmText: '删除',
    cancelText: '取消'
  })

  if (result) {
    try {
      await issueService.delete(route.params.id)
      snackbar({ message: 'Issue已删除' })
      router.push('/issues')
    } catch (error) {
      console.error('Failed to delete issue:', error)
    }
  }
}

function getStatusIcon(status) {
  const icons = {
    open: 'error',
    in_progress: 'schedule',
    closed: 'check_circle'
  }
  return icons[status] || 'help'
}

function getStatusText(status) {
  const texts = {
    open: '开放',
    in_progress: '进行中',
    closed: '已关闭'
  }
  return texts[status] || status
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

function formatDate(dateString) {
  if (!dateString) return '未知'
  const date = new Date(dateString)
  return date.toLocaleString('zh-CN')
}
</script>

<style scoped>
.issue-header-card {
  padding: 24px;
}

.issue-title {
  font-size: 24px;
  font-weight: 500;
  margin: 0;
  flex-grow: 1;
}

.issue-number {
  font-size: 14px;
  color: var(--mdui-color-on-surface-variant);
}

.issue-body {
  padding: 24px;
}

.issue-meta {
  display: flex;
  align-items: center;
  gap: 12px;
}

.author-name {
  font-weight: 500;
  color: var(--mdui-color-on-surface);
}

.created-date {
  font-size: 12px;
  color: var(--mdui-color-on-surface-variant);
}

.issue-description {
  white-space: pre-wrap;
  line-height: 1.6;
  color: var(--mdui-color-on-surface);
}

.issue-labels {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.comments-section {
  padding: 24px;
}

.comments-title {
  margin: 0 0 16px;
  font-size: 18px;
  font-weight: 500;
}

.no-comments {
  text-align: center;
  padding: 32px;
  color: var(--mdui-color-on-surface-variant);
}

.comment-item {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--mdui-color-outline-variant);
}

.comment-item:last-child {
  border-bottom: none;
}

.comment-content {
  flex-grow: 1;
}

.comment-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.comment-date {
  font-size: 12px;
  color: var(--mdui-color-on-surface-variant);
}

.comment-body {
  white-space: pre-wrap;
  line-height: 1.5;
  color: var(--mdui-color-on-surface);
}

.add-comment {
  border-top: 1px solid var(--mdui-color-outline-variant);
  padding-top: 16px;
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

.align-items-start {
  align-items: flex-start;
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

.mt-2 {
  margin-top: 8px;
}

.mt-3 {
  margin-top: 16px;
}

.flex-grow {
  flex-grow: 1;
}
</style>
