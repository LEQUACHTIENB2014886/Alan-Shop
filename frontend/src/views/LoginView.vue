<script setup>
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Eye, EyeOff, LogIn, ShieldCheck } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const ui = useUiStore()

const email = ref('')
const password = ref('')
const showPw = ref(false)
const error = ref('')
const googleClientId = ref(import.meta.env.VITE_GOOGLE_CLIENT_ID || '')
const googleBtnContainer = ref(null)
const googleReady = ref(false)

function finishLogin(user) {
  ui.notify(`${ui.lang === 'vi' ? 'Chào mừng trở lại' : '歡迎回來'}, ${user.full_name}!`)
  const redirect = route.query.redirect || '/'
  router.push(redirect)
}

async function handleSubmit() {
  error.value = ''
  try {
    const user = await auth.login(email.value, password.value)
    finishLogin(user)
  } catch (err) {
    error.value = err.message
  }
}

async function handleGoogleCallback(response) {
  if (!response?.credential) return
  error.value = ''
  try {
    const user = await auth.loginWithGoogle(response.credential)
    finishLogin(user)
  } catch (err) {
    error.value = err.message
  }
}

function loadGoogleScript() {
  return new Promise((resolve, reject) => {
    if (window.google?.accounts?.id) {
      resolve()
      return
    }
    const existing = document.querySelector('script[src="https://accounts.google.com/gsi/client"]')
    if (existing) {
      existing.addEventListener('load', resolve)
      existing.addEventListener('error', reject)
      return
    }
    const script = document.createElement('script')
    script.src = 'https://accounts.google.com/gsi/client'
    script.async = true
    script.defer = true
    script.onload = resolve
    script.onerror = reject
    document.head.appendChild(script)
  })
}

onMounted(async () => {
  if (!googleClientId.value) {
    try {
      const cfg = await api.authConfig()
      if (cfg.google_client_id) {
        googleClientId.value = cfg.google_client_id
      }
    } catch {}
  }

  if (googleClientId.value) {
    try {
      await loadGoogleScript()
      window.google.accounts.id.initialize({
        client_id: googleClientId.value,
        callback: handleGoogleCallback,
      })
      if (googleBtnContainer.value) {
        window.google.accounts.id.renderButton(googleBtnContainer.value, {
          theme: ui.dark ? 'filled_black' : 'outline',
          size: 'large',
          shape: 'pill',
          width: 340,
          text: 'signin_with',
          locale: ui.lang === 'vi' ? 'vi' : 'zh_TW',
        })
        googleReady.value = true
      }
    } catch {}
  }
})
</script>

<template>
  <div class="max-w-md mx-auto px-4 py-12">
    <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 sm:p-8 shadow-xl">
      <div class="text-center mb-6">
        <div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-brand-500 to-brand-700 text-white flex items-center justify-center mx-auto mb-3 text-xl shadow-md">
          🇻🇳
        </div>
        <h1 class="text-2xl font-extrabold">{{ ui.t('login') }}</h1>
        <p class="text-sm text-stone-500 mt-1">
          {{ ui.lang === 'vi' ? 'Đăng nhập để mua sắm và theo dõi đơn hàng' : '登入會員輕鬆購物與追蹤訂單' }}
        </p>
      </div>

      <!-- Google / Gmail Sign-In -->
      <div class="mb-5">
        <div
          v-show="googleReady"
          ref="googleBtnContainer"
          class="flex justify-center"
        ></div>

        <button
          v-if="!googleReady"
          type="button"
          @click="error = ui.lang === 'vi' ? 'Vui lòng cấu hình GOOGLE_CLIENT_ID trong Vercel Environment Variables để kích hoạt nút đăng nhập nhanh bằng Gmail. Bạn vẫn có thể đăng nhập bằng Email & Mật khẩu bên dưới.' : '請於 Vercel 環境變數設定 GOOGLE_CLIENT_ID 以啟用 Google 一鍵登入，您仍可使用下方 Email 與密碼登入。'"
          class="w-full py-2.5 px-4 rounded-xl border border-cream-300 dark:border-stone-700 bg-white dark:bg-stone-950 hover:bg-cream-50 dark:hover:bg-stone-800 font-semibold text-sm flex items-center justify-center gap-2.5 transition"
        >
          <svg class="w-5 h-5" viewBox="0 0 24 24">
            <path fill="#EA4335" d="M12 5.04c1.9 0 3.53.66 4.84 1.94l3.6-3.6C18.26 1.33 15.4 0 12 0 7.31 0 3.25 2.69 1.28 6.6l4.2 3.26C6.48 6.95 9.02 5.04 12 5.04z"/>
            <path fill="#4285F4" d="M23.49 12.27c0-.79-.07-1.54-.19-2.27H12v4.51h6.47c-.29 1.48-1.14 2.73-2.4 3.58l3.76 2.92c2.2-2.03 3.66-5.02 3.66-8.74z"/>
            <path fill="#FBBC05" d="M5.48 14.14a7.17 7.17 0 0 1 0-4.28L1.28 6.6A11.99 11.99 0 0 0 0 12c0 1.94.46 3.77 1.28 5.4l4.2-3.26z"/>
            <path fill="#34A853" d="M12 24c3.24 0 5.95-1.08 7.93-2.91l-3.76-2.92c-1.08.72-2.45 1.16-4.17 1.16-2.98 0-5.52-1.91-6.52-4.57l-4.2 3.26C3.25 21.31 7.31 24 12 24z"/>
          </svg>
          <span>{{ ui.lang === 'vi' ? 'Tiếp tục với Google (Gmail)' : '使用 Google (Gmail) 帳號登入' }}</span>
        </button>
      </div>

      <!-- Divider -->
      <div class="relative my-5">
        <div class="absolute inset-0 flex items-center">
          <div class="w-full border-t border-cream-200 dark:border-stone-800"></div>
        </div>
        <div class="relative flex justify-center text-xs">
          <span class="px-3 bg-white dark:bg-stone-900 text-stone-400 font-medium">
            {{ ui.lang === 'vi' ? 'hoặc đăng nhập bằng Gmail / Email' : '或使用 Email 登入' }}
          </span>
        </div>
      </div>

      <!-- Email / Password Form -->
      <form @submit.prevent="handleSubmit" class="space-y-4">
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">Email / Gmail</label>
          <input
            v-model="email"
            type="email"
            required
            autocomplete="email"
            placeholder="example@gmail.com"
            class="w-full px-4 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>

        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.lang === 'vi' ? 'Mật khẩu' : '密碼' }}</label>
          <div class="relative">
            <input
              v-model="password"
              :type="showPw ? 'text' : 'password'"
              required
              autocomplete="current-password"
              placeholder="••••••••"
              class="w-full px-4 py-2.5 pr-10 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
            />
            <button
              type="button"
              @click="showPw = !showPw"
              class="absolute right-3 top-1/2 -translate-y-1/2 text-stone-400 hover:text-stone-600"
            >
              <EyeOff v-if="showPw" class="w-4 h-4" />
              <Eye v-else class="w-4 h-4" />
            </button>
          </div>
        </div>

        <p v-if="error" class="text-xs text-red-500 font-medium leading-relaxed">{{ error }}</p>

        <button
          type="submit"
          :disabled="auth.loading"
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-bold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
        >
          <LogIn class="w-4 h-4" />
          <span>{{ auth.loading ? '...' : ui.t('login') }}</span>
        </button>
      </form>

      <div class="mt-5 flex items-center justify-center gap-1.5 text-[11px] text-stone-400">
        <ShieldCheck class="w-3.5 h-3.5 text-emerald-500" />
        <span>{{ ui.lang === 'vi' ? 'Bảo mật mã hóa SSL & JWT' : 'SSL 與 JWT 加密安全連線' }}</span>
      </div>

      <p class="text-center text-sm text-stone-500 mt-5 pt-4 border-t border-cream-200 dark:border-stone-800">
        {{ ui.lang === 'vi' ? 'Chưa có tài khoản?' : '還沒有帳號？' }}
        <RouterLink to="/register" class="text-brand-600 font-bold hover:underline">{{ ui.t('register') }}</RouterLink>
      </p>
    </div>
  </div>
</template>
