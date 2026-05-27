import axios from 'axios';

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || '',
  headers: { 'Content-Type': 'application/json' },
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response && error.response.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// Auth
export const checkSetupStatus = () => api.get('/api/v1/auth/setup-status').then((r) => r.data);
export const register = (data) => api.post('/api/v1/auth/register', data).then((r) => r.data);
export const login = (email, password) => api.post('/api/v1/auth/login', { email, password }).then((r) => r.data);
export const logout = () => api.post('/api/v1/auth/logout').then((r) => r.data);

// Posts
export const getPosts = (params) => api.get('/api/v1/posts', { params }).then((r) => r.data);
export const getPost = (id) => api.get(`/api/v1/posts/${id}`).then((r) => r.data);
export const createPost = (data) => api.post('/api/v1/posts', data).then((r) => r.data);
export const updatePost = (id, data) => api.put(`/api/v1/posts/${id}`, data).then((r) => r.data);
export const deletePost = (id) => api.delete(`/api/v1/posts/${id}`).then((r) => r.data);

// Platforms
export const getPlatforms = () => api.get('/api/v1/platforms').then((r) => r.data);
export const getPlatform = (id) => api.get(`/api/v1/platforms/${id}`).then((r) => r.data);
export const createPlatform = (data) => api.post('/api/v1/platforms', data).then((r) => r.data);
export const updatePlatform = (id, data) => api.put(`/api/v1/platforms/${id}`, data).then((r) => r.data);
export const deletePlatform = (id) => api.delete(`/api/v1/platforms/${id}`).then((r) => r.data);

// Accounts
export const getAccounts = (params) => api.get('/api/v1/accounts', { params }).then((r) => r.data);
export const getAccount = (id) => api.get(`/api/v1/accounts/${id}`).then((r) => r.data);
export const createAccount = (data) => api.post('/api/v1/accounts', data).then((r) => r.data);
export const updateAccount = (id, data) => api.put(`/api/v1/accounts/${id}`, data).then((r) => r.data);
export const deleteAccount = (id) => api.delete(`/api/v1/accounts/${id}`).then((r) => r.data);

// Calendar (scheduled posts)
export const getScheduledPosts = (params) => api.get('/api/v1/calendar', { params }).then((r) => r.data);
export const getScheduledPost = (id) => api.get(`/api/v1/calendar/${id}`).then((r) => r.data);
export const createScheduledPost = (data) => api.post('/api/v1/calendar', data).then((r) => r.data);
export const updateScheduledPost = (id, data) => api.put(`/api/v1/calendar/${id}`, data).then((r) => r.data);
export const deleteScheduledPost = (id) => api.delete(`/api/v1/calendar/${id}`).then((r) => r.data);

// User Settings
export const getUserSettings = () => api.get('/api/v1/settings').then((r) => r.data);
export const updateUserSettings = (data) => api.put('/api/v1/settings', data).then((r) => r.data);

export default api;
