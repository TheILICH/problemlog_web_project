import { api, toQuery } from './api.js';

export const overviewService = {
  get: () => api('GET', '/overview'),
};

export const authService = {
  signup: (username, password) => api('POST', '/auth/signup', { username, password }),
  login: (username, password) => api('POST', '/auth/login', { username, password }),
  logout: () => api('POST', '/auth/logout'),
};

export const profileService = {
  getMe: () => api('GET', '/me'),
  updateUsername: (username) => api('PATCH', '/me', { username }),
  changePassword: (currentPassword, newPassword) =>
    api('PUT', '/me/password', { current_password: currentPassword, new_password: newPassword }),
  updateProfile: (payload) => api('PUT', '/me/profile', payload),
  deleteAccount: () => api('DELETE', '/me'),
};

export const problemsService = {
  list: (filters) => api('GET', `/problems${toQuery(filters)}`),
  get: (id) => api('GET', `/problems/${encodeURIComponent(id)}`),
  create: (payload) => api('POST', '/problems', payload),
  replace: (id, payload) => api('PUT', `/problems/${encodeURIComponent(id)}`, payload),
  patch: (id, payload) => api('PATCH', `/problems/${encodeURIComponent(id)}`, payload),
  remove: (id) => api('DELETE', `/problems/${encodeURIComponent(id)}`),

  listAttempts: (problemId) => api('GET', `/problems/${encodeURIComponent(problemId)}/attempts`),
  addAttempt: (problemId, payload) => api('POST', `/problems/${encodeURIComponent(problemId)}/attempts`, payload),
  deleteAttempt: (problemId, attemptId) =>
    api('DELETE', `/problems/${encodeURIComponent(problemId)}/attempts/${encodeURIComponent(attemptId)}`),

  listTags: (problemId) => api('GET', `/problems/${encodeURIComponent(problemId)}/tags`),
  attachTag: (problemId, tagId) =>
    api('PUT', `/problems/${encodeURIComponent(problemId)}/tags/${encodeURIComponent(tagId)}`),
  detachTag: (problemId, tagId) =>
    api('DELETE', `/problems/${encodeURIComponent(problemId)}/tags/${encodeURIComponent(tagId)}`),
};

export const tagsService = {
  list: (filters) => api('GET', `/tags${toQuery(filters)}`),
  get: (id) => api('GET', `/tags/${encodeURIComponent(id)}`),
  create: (payload) => api('POST', '/tags', payload),
  update: (id, payload) => api('PATCH', `/tags/${encodeURIComponent(id)}`, payload),
  remove: (id) => api('DELETE', `/tags/${encodeURIComponent(id)}`),
};

export const insightsService = {
  stats: () => api('GET', '/stats'),
  review: () => api('GET', '/review'),
};
