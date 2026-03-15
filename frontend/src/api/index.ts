import axios from 'axios'
import { useAuthStore } from '../store/auth'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL ?? '',
})

api.interceptors.request.use((config) => {
  const token = useAuthStore.getState().accessToken
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

let isRefreshing = false
let refreshQueue: Array<(token: string) => void> = []

api.interceptors.response.use(
  (res) => res,
  async (error) => {
    const original = error.config
    if (error.response?.status !== 401 || original._retry) {
      return Promise.reject(error)
    }
    original._retry = true

    if (isRefreshing) {
      return new Promise((resolve) => {
        refreshQueue.push((token) => {
          original.headers.Authorization = `Bearer ${token}`
          resolve(api(original))
        })
      })
    }

    isRefreshing = true
    try {
      const refreshToken = useAuthStore.getState().refreshToken
      const { data } = await axios.post('/api/auth/refresh', { refresh_token: refreshToken })
      useAuthStore.getState().setTokens({
        accessToken: data.access_token,
        refreshToken: data.refresh_token,
      })
      refreshQueue.forEach((cb) => cb(data.access_token))
      refreshQueue = []
      original.headers.Authorization = `Bearer ${data.access_token}`
      return api(original)
    } catch {
      useAuthStore.getState().logout()
      window.location.href = '/login'
      return Promise.reject(error)
    } finally {
      isRefreshing = false
    }
  },
)

// ── Auth ───────────────────────────────────────────────────────────────────────
export const authApi = {
  register: (body: { email: string; password: string; full_name: string; phone: string; role: string }) =>
    api.post('/api/auth/register', body),
  login: (body: { email: string; password: string }) => api.post('/api/auth/login', body),
}

// ── Properties ────────────────────────────────────────────────────────────────
export const propertyApi = {
  list: () => api.get('/api/properties'),
  get: (id: string) => api.get(`/api/properties/${id}`),
  create: (body: object) => api.post('/api/properties', body),
  update: (id: string, body: object) => api.put(`/api/properties/${id}`, body),
  delete: (id: string) => api.delete(`/api/properties/${id}`),
}

// ── Leases ────────────────────────────────────────────────────────────────────
export const leaseApi = {
  list: (propertyId?: string) => api.get('/api/leases', { params: { property_id: propertyId } }),
  get: (id: string) => api.get(`/api/leases/${id}`),
  create: (body: object) => api.post('/api/leases', body),
  updateStatus: (id: string, status: string) => api.patch(`/api/leases/${id}/status`, { status }),
}

// ── Payments ──────────────────────────────────────────────────────────────────
export const paymentApi = {
  list: (params?: { lease_id?: string; status?: string }) => api.get('/api/payments', { params }),
  updateStatus: (id: string, body: object) => api.patch(`/api/payments/${id}/status`, body),
}

// ── Meter readings ────────────────────────────────────────────────────────────
export const meterApi = {
  list: (leaseId: string, type?: string) =>
    api.get('/api/meter-readings', { params: { lease_id: leaseId, type } }),
  submit: (body: object) => api.post('/api/meter-readings', body),
}

// ── Notifications ─────────────────────────────────────────────────────────────
export const notifApi = {
  list: (isRead?: boolean) => api.get('/api/notifications', { params: { is_read: isRead } }),
  markRead: (id: string) => api.patch(`/api/notifications/${id}/read`, {}),
}

export default api
