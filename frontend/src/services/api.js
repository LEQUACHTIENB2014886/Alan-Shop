const API_BASE = import.meta.env.VITE_API_BASE_URL || ''

async function request(path, options = {}) {
  const token = localStorage.getItem('alan_token')
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {}),
  }
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  })

  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    const err = new Error(data.error || `Request failed (${res.status})`)
    err.status = res.status
    err.data = data
    throw err
  }
  return data
}

export const api = {
  // Health
  health: () => request('/api/health'),

  // Auth
  authConfig: () => request('/api/auth/config'),
  login: (payload) => request('/api/auth/login', { method: 'POST', body: JSON.stringify(payload) }),
  googleLogin: (credential) => request('/api/auth/google', { method: 'POST', body: JSON.stringify({ credential }) }),
  register: (payload) => request('/api/auth/register', { method: 'POST', body: JSON.stringify(payload) }),
  me: () => request('/api/auth/me'),
  updateProfile: (payload) => request('/api/auth/profile', { method: 'PUT', body: JSON.stringify(payload) }),
  changePassword: (payload) => request('/api/auth/password', { method: 'PUT', body: JSON.stringify(payload) }),

  // Products
  getProducts: (params = {}) => {
    const qs = new URLSearchParams(
      Object.entries(params).filter(([, v]) => v !== '' && v !== undefined && v !== null)
    ).toString()
    return request(`/api/products${qs ? `?${qs}` : ''}`)
  },
  getProduct: (id) => request(`/api/products/${id}`),

  // Vouchers & Orders
  getVouchers: () => request('/api/vouchers'),
  validateVoucher: (code, subtotal, deliveryMethod = 'home_delivery') =>
    request(`/api/vouchers/validate?code=${encodeURIComponent(code)}&subtotal=${subtotal}&delivery_method=${encodeURIComponent(deliveryMethod)}`),
  createOrder: (payload) => request('/api/orders', { method: 'POST', body: JSON.stringify(payload) }),
  myOrders: () => request('/api/orders/mine'),
  trackOrder: (code) => request(`/api/orders/track/${encodeURIComponent(code)}`),

  // Admin
  adminDashboard: () => request('/api/admin/dashboard'),
  adminUploadImage: async (file) => {
    const token = localStorage.getItem('alan_token')
    const formData = new FormData()
    formData.append('file', file)
    const res = await fetch(`${API_BASE}/api/admin/images`, {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: formData,
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(data.error || `Upload failed (${res.status})`)
    return data
  },
  adminCreateProduct: (payload) => request('/api/admin/products', { method: 'POST', body: JSON.stringify(payload) }),
  adminUpdateProduct: (id, payload) => request(`/api/admin/products/${id}`, { method: 'PUT', body: JSON.stringify(payload) }),
  adminDeleteProduct: (id) => request(`/api/admin/products/${id}`, { method: 'DELETE' }),
  adminListOrders: (params = {}) => {
    const qs = new URLSearchParams(
      Object.entries(params).filter(([, v]) => v !== '' && v !== undefined && v !== null)
    ).toString()
    return request(`/api/admin/orders${qs ? `?${qs}` : ''}`)
  },
  adminUpdateOrderStatus: (id, payload) =>
    request(`/api/admin/orders/${id}/status`, { method: 'PATCH', body: JSON.stringify(payload) }),
  adminDeleteOrder: (id) => request(`/api/admin/orders/${id}`, { method: 'DELETE' }),
  adminListUsers: () => request('/api/admin/users'),
  adminUpdateUser: (id, payload) => request(`/api/admin/users/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
}
