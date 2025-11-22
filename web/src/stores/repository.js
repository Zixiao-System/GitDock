import { defineStore } from 'pinia'
import { ref } from 'vue'
import { repositoryService } from '@/services'

export const useRepositoryStore = defineStore('repository', () => {
  const repositories = ref([])
  const currentRepository = ref(null)
  const loading = ref(false)

  async function fetchRepositories() {
    loading.value = true
    try {
      repositories.value = await repositoryService.list()
    } finally {
      loading.value = false
    }
  }

  async function fetchRepository(id) {
    loading.value = true
    try {
      currentRepository.value = await repositoryService.get(id)
    } finally {
      loading.value = false
    }
  }

  async function createRepository(data) {
    const repo = await repositoryService.create(data)
    repositories.value.unshift(repo)
    return repo
  }

  async function updateRepository(id, data) {
    const repo = await repositoryService.update(id, data)
    const index = repositories.value.findIndex(r => r.id === id)
    if (index !== -1) {
      repositories.value[index] = repo
    }
    if (currentRepository.value?.id === id) {
      currentRepository.value = repo
    }
    return repo
  }

  async function deleteRepository(id) {
    await repositoryService.delete(id)
    repositories.value = repositories.value.filter(r => r.id !== id)
  }

  return {
    repositories,
    currentRepository,
    loading,
    fetchRepositories,
    fetchRepository,
    createRepository,
    updateRepository,
    deleteRepository
  }
})
