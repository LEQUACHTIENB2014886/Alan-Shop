import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api } from '@/services/api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(JSON.parse(localStorage.getItem('alan_user') || 'null'))
  const token = ref(localStorage.getItem('alan_token') || '')
  const loading = ref(false)

  const isAuthenticated = computed(() => !!token.value && !!user.value)
  const isAdmin = computed(() => user.value?.role === 'admin')
  const isStaff = computed(() => user.value?.role === 'staff')
  const canAccessAdmin = computed(() => ['admin', 'staff'].includes(user.value?.role))

  function setSession(newToken, newUser) {
    token.value = newToken
    user.value = newUser
    localStorage.setItem('alan_token', newToken)
    localStorage.setItem('alan_user', JSON.stringify(newUser))
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem('alan_token')
    localStorage.removeItem('alan_user')
  }

  async function fetchMe() {
    if (!token.value) return null
    try {
      const data = await api.me()
      user.value = data.user
      localStorage.setItem('alan_user', JSON.stringify(data.user))
      return data.user
    } catch {
      logout()
      return null
    }
  }

  async function requestOTP(email) {
    loading.value = true
    try {
      return await api.requestOTP(email)
    } finally {
      loading.value = false
    }
  }

  async function verifyOTP(email, code, fullName = '') {
    loading.value = true
    try {
      const data = await api.verifyOTP({ email, code, full_name: fullName })
      setSession(data.token, data.user)
      return data.user
    } finally {
      loading.value = false
    }
  }

  async function updateProfile(payload) {
    const data = await api.updateProfile(payload)
    user.value = data.user
    localStorage.setItem('alan_user', JSON.stringify(data.user))
    return data.user
  }

  return {
    user,
    token,
    loading,
    isAuthenticated,
    isAdmin,
    isStaff,
    canAccessAdmin,
    requestOTP,
    verifyOTP,
    logout,
    fetchMe,
    updateProfile,
  }
})
