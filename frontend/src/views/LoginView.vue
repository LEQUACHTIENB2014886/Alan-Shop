<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Mail, Lock, Eye, EyeOff, LogIn, UserPlus, KeyRound, ShieldCheck, ArrowLeft, RefreshCw } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const ui = useUiStore()

// 'password' (Account Login) | 'otp' (Passwordless Email Verification)
const loginMethod = ref('password')

// Account Login
const email = ref('')
const password = ref('')
const showPw = ref(false)

// Passwordless Email Verification (Magic Link + 6-digit OTP)
const otpStep = ref(1)
const otpEmail = ref('')
const otpCode = ref('')
const cooldown = ref(0)
let timer = null

// Google (Gmail) OAuth
const googleClientId = ref(import.meta.env.VITE_GOOGLE_CLIENT_ID || '')
const googleBtnContainer = ref(null)
const googleReady = ref(false)

const error = ref('')
const verifyingLink = ref(false)

function finishAuth(user) {
  ui.notify(`${ui.t('welcomeBack')}, ${user.full_name}!`)
  const redirect = route.query.redirect || '/'
  router.push(redirect)
}

async function handlePasswordLogin() {
  error.value = ''
  try {
    const user = await auth.login(email.value.trim(), password.value)
    finishAuth(user)
  } catch (err) {
    error.value = err.message
  }
}

function startCooldown() {
  cooldown.value = 60
  clearInterval(timer)
  timer = setInterval(() => {
    cooldown.value--
    if (cooldown.value <= 0) clearInterval(timer)
  }, 1000)
}

async function handleRequestOTP() {
  error.value = ''
  try {
    await auth.requestOTP(otpEmail.value.trim())
    otpStep.value = 2
    startCooldown()
    ui.notify(ui.t('otpSentToast'))
  } catch (err) {
    error.value = err.message
  }
}

async function handleVerifyOTP() {
  error.value = ''
  const clean = otpCode.value.replace(/\D/g, '').slice(0, 6)
  if (clean.length !== 6) {
    error.value = ui.t('otpMustBe6')
    return
  }
  try {
    const user = await auth.verifyOTP(otpEmail.value.trim(), clean)
    finishAuth(user)
  } catch (err) {
    error.value = err.message
  }
}

async function handleGoogleCallback(response) {
  if (!response?.credential) return
  error.value = ''
  try {
    const user = await auth.loginWithGoogle(response.credential)
    finishAuth(user)
  } catch (err) {
    error.value = err.message
  }
}

function loadGoogleScript() {
  return new Promise((resolve, reject) => {
    if (window.google?.accounts?.id) return resolve()
    const existing = document.querySelector('script[src="https://accounts.google.com/gsi/client"]')
    if (existing) {
      existing.addEventListener('load', resolve)
      existing.addEventListener('error', reject)
      return
    }
    const s = document.createElement('script')
    s.src = 'https://accounts.google.com/gsi/client'
    s.async = true
    s.defer = true
    s.onload = resolve
    s.onerror = reject
    document.head.appendChild(s)
  })
}

onMounted(async () => {
  // 1. Handle 1-click Magic Link from Gmail (?email=...&code=...)
  const qEmail = String(route.query.email || '').trim()
  const qCode = String(route.query.code || '').replace(/\D/g, '').slice(0, 6)
  if (qEmail && qCode.length === 6) {
    loginMethod.value = 'otp'
    otpEmail.value = qEmail
    otpCode.value = qCode
    otpStep.value = 2
    verifyingLink.value = true
    try {
      const user = await auth.verifyOTP(qEmail, qCode)
      finishAuth(user)
      return
    } catch (err) {
      error.value = err.message
    } finally {
      verifyingLink.value = false
    }
  }

  // 2. Load Google Sign-In if GOOGLE_CLIENT_ID is configured
  try {
    const cfg = await api.authConfig()
    if (cfg.google_client_id) {
      googleClientId.value = cfg.google_client_id
    }
  } catch {}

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
          text: 'continue_with',
          locale: ui.lang === 'zh' ? 'zh_TW' : ui.lang,
        })
        googleReady.value = true
      }
    } catch {}
  }
})

onUnmounted(() => clearInterval(timer))
</script>

<template>
  <div class="max-w-md mx-auto px-4 py-10 sm:py-12">
    <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 sm:p-8 shadow-xl">
      <!-- Brand Header -->
      <div class="text-center mb-6">
        <div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-brand-500 to-brand-700 text-white flex items-center justify-center mx-auto mb-3 text-xl shadow-md">
          🇻🇳
        </div>
        <h1 class="text-2xl font-extrabold">{{ ui.t('login') }}</h1>
        <p class="text-sm text-stone-500 mt-1">{{ ui.t('loginSub') }}</p>
      </div>

      <!-- 1. Account Login (Email + Password) OR Passwordless Email OTP -->
      <div v-if="verifyingLink" class="text-center py-8 text-sm text-stone-500">
        {{ ui.lang === 'vi' ? 'Đang xác nhận email và đăng nhập...' : ui.lang === 'en' ? 'Verifying email...' : '正在驗證信箱...' }}
      </div>

      <form v-else-if="loginMethod === 'password'" @submit.prevent="handlePasswordLogin" class="space-y-4">
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">Email</label>
          <div class="relative">
            <Mail class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              v-model="email"
              type="email"
              required
              autocomplete="email"
              placeholder="example@gmail.com"
              class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
            />
          </div>
        </div>

        <div>
          <div class="flex items-center justify-between mb-1.5">
            <label class="text-xs font-semibold text-stone-500">{{ ui.t('password') }}</label>
            <button
              type="button"
              @click="loginMethod = 'otp'; error = ''"
              class="text-xs font-semibold text-brand-600 hover:underline flex items-center gap-1"
            >
              <KeyRound class="w-3 h-3" />
              {{ ui.lang === 'vi' ? 'Đăng nhập bằng mã Email' : ui.lang === 'en' ? 'Sign in with Email Code' : '使用信箱驗證碼登入' }}
            </button>
          </div>
          <div class="relative">
            <Lock class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              v-model="password"
              :type="showPw ? 'text' : 'password'"
              required
              autocomplete="current-password"
              placeholder="••••••••"
              class="w-full pl-10 pr-10 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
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
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-bold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
        >
          <LogIn class="w-4 h-4" />
          <span>{{ auth.loading ? '...' : ui.t('login') }}</span>
        </button>
      </form>

      <!-- Passwordless Email Verification Sub-flow -->
      <div v-else class="space-y-4">
        <form v-if="otpStep === 1" @submit.prevent="handleRequestOTP" class="space-y-4">
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1.5">Email / Gmail</label>
            <div class="relative">
              <Mail class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
              <input
                v-model="otpEmail"
                type="email"
                required
                placeholder="example@gmail.com"
                class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
              />
            </div>
          </div>
          <p v-if="error" class="text-xs text-red-500 font-medium leading-relaxed">{{ error }}</p>
          <button
            type="submit"
            :disabled="auth.loading"
            class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-bold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
          >
            <KeyRound class="w-4 h-4" />
            <span>{{ auth.loading ? '...' : ui.t('sendCode') }}</span>
          </button>
        </form>

        <form v-else @submit.prevent="handleVerifyOTP" class="space-y-4">
          <p class="text-xs text-center text-stone-500">{{ ui.t('otpSentTo', { email: otpEmail }) }}</p>
          <input
            v-model="otpCode"
            type="text"
            inputmode="numeric"
            maxlength="6"
            required
            autofocus
            placeholder="000000"
            class="w-full px-4 py-3 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-center text-xl font-mono font-extrabold tracking-[0.5em]"
          />
          <p v-if="error" class="text-xs text-red-500 font-medium text-center">{{ error }}</p>
          <button
            type="submit"
            :disabled="auth.loading"
            class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-bold"
          >
            {{ auth.loading ? '...' : ui.t('verifyAndLogin') }}
          </button>
          <div class="flex justify-between text-xs">
            <button type="button" @click="otpStep = 1" class="text-stone-500 flex items-center gap-1">
              <ArrowLeft class="w-3.5 h-3.5" /> {{ ui.t('changeEmail') }}
            </button>
            <button type="button" :disabled="cooldown > 0" @click="handleRequestOTP" class="text-brand-600 font-bold disabled:opacity-40 flex items-center gap-1">
              <RefreshCw class="w-3.5 h-3.5" />
              {{ cooldown > 0 ? ui.t('resendIn', { secs: cooldown }) : ui.t('resendCode') }}
            </button>
          </div>
        </form>

        <button
          type="button"
          @click="loginMethod = 'password'; otpStep = 1; error = ''"
          class="w-full text-center text-xs text-stone-500 hover:text-brand-600 font-semibold"
        >
          ← {{ ui.lang === 'vi' ? 'Quay lại đăng nhập bằng mật khẩu' : ui.lang === 'en' ? 'Back to Password Login' : '返回密碼登入' }}
        </button>
      </div>

      <!-- Divider -->
      <div class="relative my-6">
        <div class="absolute inset-0 flex items-center">
          <div class="w-full border-t border-cream-200 dark:border-stone-800"></div>
        </div>
        <div class="relative flex justify-center text-xs">
          <span class="px-3 bg-white dark:bg-stone-900 text-stone-400 font-medium uppercase tracking-wider">
            {{ ui.lang === 'vi' ? 'hoặc' : ui.lang === 'en' ? 'or' : '或' }}
          </span>
        </div>
      </div>

      <!-- 2. Sign in with Google (Gmail) -->
      <div>
        <div v-show="googleReady" ref="googleBtnContainer" class="flex justify-center"></div>

        <button
          v-if="!googleReady"
          type="button"
          @click="error = ui.t('googleNotConfigured')"
          class="w-full py-2.5 px-4 rounded-xl border border-cream-300 dark:border-stone-700 bg-white dark:bg-stone-950 hover:bg-cream-50 dark:hover:bg-stone-800 font-semibold text-sm flex items-center justify-center gap-2.5 transition"
        >
          <svg class="w-5 h-5" viewBox="0 0 24 24">
            <path fill="#EA4335" d="M12 5.04c1.9 0 3.53.66 4.84 1.94l3.6-3.6C18.26 1.33 15.4 0 12 0 7.31 0 3.25 2.69 1.28 6.6l4.2 3.26C6.48 6.95 9.02 5.04 12 5.04z"/>
            <path fill="#4285F4" d="M23.49 12.27c0-.79-.07-1.54-.19-2.27H12v4.51h6.47c-.29 1.48-1.14 2.73-2.4 3.58l3.76 2.92c2.2-2.03 3.66-5.02 3.66-8.74z"/>
            <path fill="#FBBC05" d="M5.48 14.14a7.17 7.17 0 0 1 0-4.28L1.28 6.6A11.99 11.99 0 0 0 0 12c0 1.94.46 3.77 1.28 5.4l4.2-3.26z"/>
            <path fill="#34A853" d="M12 24c3.24 0 5.95-1.08 7.93-2.91l-3.76-2.92c-1.08.72-2.45 1.16-4.17 1.16-2.98 0-5.52-1.91-6.52-4.57l-4.2 3.26C3.25 21.31 7.31 24 12 24z"/>
          </svg>
          <span>{{ ui.t('loginWithGoogle') }}</span>
        </button>
      </div>

      <!-- 3. Register CTA (E-commerce style) -->
      <div class="mt-6 pt-5 border-t border-cream-200 dark:border-stone-800 space-y-3 text-center">
        <p class="text-xs text-stone-500">{{ ui.t('noAccount') }}</p>
        <RouterLink
          to="/register"
          class="w-full py-2.5 px-4 rounded-xl border-2 border-brand-600/80 text-brand-600 dark:text-brand-400 hover:bg-brand-50 dark:hover:bg-brand-900/20 font-bold text-sm flex items-center justify-center gap-2 transition"
        >
          <UserPlus class="w-4 h-4" />
          <span>{{ ui.t('register') }}</span>
        </RouterLink>

        <div class="pt-1 flex items-center justify-center gap-1.5 text-[11px] text-stone-400">
          <ShieldCheck class="w-3.5 h-3.5 text-emerald-500" />
          <span>{{ ui.t('sslBadge') }} • 30-day session</span>
        </div>
      </div>
    </div>
  </div>
</template>
