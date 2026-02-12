import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 15000,
})

// 响应拦截器
api.interceptors.response.use(
  (response) => response,
  (error) => {
    console.error('API Error:', error.response?.data || error.message)
    return Promise.reject(error)
  }
)

// ========== 会员管理 ==========
export const getMembers = (params) => api.get('/members', { params })
export const getMember = (id) => api.get(`/members/${id}`)
export const createMember = (data) => api.post('/members', data)
export const updateMember = (id, data) => api.put(`/members/${id}`, data)
export const deleteMember = (id, data) => api.post(`/members/${id}/delete`, data)

// ========== 交易管理 ==========
export const recharge = (id, data) => api.post(`/members/${id}/recharge`, data)
export const deduct = (id, data) => api.post(`/members/${id}/deduct`, data)
export const getTransactions = (id, params) => api.get(`/members/${id}/transactions`, { params })

// ========== 系统设置 ==========
export const getSettings = () => api.get('/settings')
export const updateSettings = (data) => api.put('/settings', data)

// ========== 数据统计 ==========
export const getStats = () => api.get('/stats')

// ========== 系统日志 ==========
export const getLogs = (params) => api.get('/logs', { params })

// ========== 数据备份 ==========
export const manualBackup = () => api.post('/backup')
export const sendBackupEmail = () => api.post('/backup/send-email')
export const downloadBackup = () => api.get('/backup/download', { responseType: 'blob' })

// ========== 数据恢复 ==========
export const restoreFromExcel = (formData) => api.post('/restore', formData, {
  headers: { 'Content-Type': 'multipart/form-data' },
  timeout: 60000,
})

export default api
