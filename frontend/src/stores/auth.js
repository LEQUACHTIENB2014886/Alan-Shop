import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api } from '@/services/api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(JSON.parse(localStorage.getItem('alan_user') || 'null'))
  const token = ref(localStorage.getItem('alan_token') || '')
  const refreshToken = ref(localStorage.getItem('alan_refresh') || '')
  const loading = ref(false)
  const initialized = ref(false)

  const isAuthenticated = computed(() => !!token.value && !!user.value)
  const isSuperAdmin = computed(() => !!user.value?.is_super_admin)
  const isAdmin = computed(() => user.value?.role === 'admin')
  const isStaff = computed(() => user.value?.role === 'staff')
  const canAccessAdmin = computed(() => ['admin', 'staff'].includes(user.value?.role))

  function setSession(newToken, newUser, newRefresh = '') {
    token.value = newToken
    user.value = newUser
    localStorage.setItem('alan_token', newToken)
    localStorage.setItem('alan_user', JSON.stringify(newUser))
    if (newRefresh) {
      refreshToken.value = newRefresh
      localStorage.setItem('alan_refresh', newRefresh)
    }
  }

  function clearLocalSession() {
    token.value = ''
    refreshToken.value = ''
    user.value = null
    localStorage.removeItem('alan_token')
    localStorage.removeItem('alan_refresh')
    localStorage.removeItem('alan_user')
  }

  async function logout() {
    try {
      await api.logout(refreshToken.value)
    } catch {}
    clearLocalSession()
  }

  // Restores persistent 30-day session automatically on page load or token expiry
  async function initSession() {
    if (initialized.value) return user.value
    initialized.value = true

    if (token.value) {
      try {
        const data = await api.me()
        user.value = data.user
        localStorage.setItem('alan_user', JSON.stringify(data.user))
        return data.user
      } catch {
        // Access token expired -> fall through to persistent session refresh
      }
    }

    try {
      const data = await api.refresh(refreshToken.value)
      setSession(data.token, data.user)
      return data.user
    } catch {
      clearLocalSession()
      return null
    }
  }

  async function login(email, password) {
    loading.value = true
    try {
      const data = await api.login({ email, password })
      setSession(data.token, data.user, data.refresh_token)
      return data.user
    } finally {
      loading.value = false
    }
  }

  async function loginWithGoogle(credential) {
    loading.value = true
    try {
      const data = await api.googleLogin(credential)
      setSession(data.token, data.user, data.refresh_token)
      return data.user
    } finally {
      loading.value = false
    }
  }

  async function register(payload) {
    loading.value = true
    try {
      const data = await api.register(payload)
      setSession(data.token, data.user, data.refresh_token)
      return data.user
    } finally {
      loading.value = false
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
      setSession(data.token, data.user, data.refresh_token)
      return data.user
    } finally {
      loading.value = false
    }
  }

  async function resetPassword(email, code, newPassword) {
    loading.value = true
    try {
      const data = await api.resetPassword({ email, code, new_password: newPassword })
      setSession(data.token, data.user, data.refresh_token)
      return data.user
    } finally {
      loading.value = false
    }
  }

  async function changePassword(currentPassword, newPassword) {
    const data = await api.changePassword({ current_password: currentPassword, new_password: newPassword })
    if (data.token && user.value) {
      setSession(data.token, user.value, data.refresh_token)
    }
    return data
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
    initialized,
    isAuthenticated,
    isSuperAdmin,
    isAdmin,
    isStaff,
    canAccessAdmin,
    initSession,
    login,
    loginWithGoogle,
    register,
    requestOTP,
    verifyOTP,
    resetPassword,
    changePassword,
    logout,
    updateProfile,
  }
})
