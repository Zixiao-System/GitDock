import api from './api'

export const authService = {
  login(username, password) {
    return api.post('/auth/login', { username, password })
  },

  register(data) {
    return api.post('/auth/register', data)
  },

  getCurrentUser() {
    return api.get('/users/me')
  },

  updateProfile(data) {
    return api.put('/users/me', data)
  }
}

export const repositoryService = {
  list(params) {
    return api.get('/repositories', { params })
  },

  get(id) {
    return api.get(`/repositories/${id}`)
  },

  create(data) {
    return api.post('/repositories', data)
  },

  update(id, data) {
    return api.put(`/repositories/${id}`, data)
  },

  delete(id) {
    return api.delete(`/repositories/${id}`)
  },

  getBranches(id) {
    return api.get(`/repositories/${id}/branches`)
  },

  createBranch(id, data) {
    return api.post(`/repositories/${id}/branches`, data)
  },

  deleteBranch(id, name) {
    return api.delete(`/repositories/${id}/branches/${name}`)
  },

  getCommits(id, params) {
    return api.get(`/repositories/${id}/commits`, { params })
  },

  getMembers(id) {
    return api.get(`/repositories/${id}/members`)
  },

  addMember(id, data) {
    return api.post(`/repositories/${id}/members`, data)
  },

  removeMember(id, userId) {
    return api.delete(`/repositories/${id}/members/${userId}`)
  }
}

export const issueService = {
  list(repoId) {
    return api.get(`/issues/repository/${repoId}`)
  },

  get(id) {
    return api.get(`/issues/${id}`)
  },

  create(data) {
    return api.post('/issues', data)
  },

  update(id, data) {
    return api.put(`/issues/${id}`, data)
  },

  delete(id) {
    return api.delete(`/issues/${id}`)
  },

  getComments(id) {
    return api.get(`/issues/${id}/comments`)
  },

  createComment(id, data) {
    return api.post(`/issues/${id}/comments`, data)
  }
}

export const ciService = {
  listJobs(repoId) {
    return api.get(`/ci/repository/${repoId}/jobs`)
  },

  getJob(id) {
    return api.get(`/ci/jobs/${id}`)
  },

  createJob(data) {
    return api.post('/ci/jobs', data)
  },

  getJobLogs(id) {
    return api.get(`/ci/jobs/${id}/logs`)
  }
}

export const userService = {
  list() {
    return api.get('/users')
  },

  get(id) {
    return api.get(`/users/${id}`)
  }
}
