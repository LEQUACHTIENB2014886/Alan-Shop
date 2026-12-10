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

// mode: 'login' | 'register' | 'otp'
const mode = ref(route.query.mode === 'register' ? 'register' : 'login')
const otpEnabled = ref(false)

// Login form
const loginForm = ref({ email: '', password: '' })
const showPw = ref(false)

// Register form
const regForm = ref({ full_name: '', email: '', phone: '', password: '', confirm_password: '' })

// OTP form (shown only when SMTP/Resend is configured on server)
const otpStep = ref(1)
const otpEmail = ref('')
const otpCode = ref('')
const cooldown = ref(0)
let timer = null

const error = ref('')

function finishAuth(user, isNew = false) {
  ui.notify(isNew ? ui.t('registerSuccess') : `${ui.t('welcomeBack')}, ${user.full_name}!`)
  const redirect = route.query.redirect || '/'
  router.push(redirect)
}

async function handleLogin() {
  error.value = ''
  try {
    const user = await auth.login(loginForm.value.email.trim(), loginForm.value.password)
    finishAuth(user)
  } catch (err) {
    error.value = err.message
  }
}

async function handleRegister() {
  error.value = ''
  if (regForm.value.password !== regForm.value.confirm_password) {
    error.value = ui.lang === 'vi' ? 'Mật khẩu nhập lại không khớp' : ui.lang === 'en' ? 'Passwords do not match' : '兩次輸入的密碼不一致'
    return
  }
  try {
    const user = await auth.register({
      full_name: regForm.value.full_name.trim(),
      email: regForm.value.email.trim(),
      phone: regForm.value.phone.trim(),
      password: regForm.value.password,
    })
    finishAuth(user, true)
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

function switchMode(m) {
  mode.value = m
  error.value = ''
  otpStep.value = 1
}

onMounted(async () => {
  try {
    const cfg = await api.authConfig()
    otpEnabled.value = !!cfg.otp_email_enabled
  } catch {}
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
        <h1 class="text-2xl font-extrabold">
          {{ mode === 'register' ? ui.t('register') : ui.t('login') }}
        </h1>
        <p class="text-sm text-stone-500 mt-1">
          {{ mode === 'register' ? ui.t('registerSub') : ui.t('loginSub') }}
        </p>
      </div>

      <!-- Clean Tabs: Sign In / Sign Up -->
      <div class="grid grid-cols-2 gap-1.5 p-1 rounded-2xl bg-cream-100 dark:bg-stone-950 mb-6">
        <button
          type="button"
          @click="switchMode('login')"
          class="py-2 rounded-xl text-sm font-bold transition"
          :class="mode !== 'register' ? 'bg-white dark:bg-stone-800 text-brand-600 shadow-xs' : 'text-stone-500 hover:text-stone-800 dark:hover:text-stone-200'"
        >
          {{ ui.t('login') }}
        </button>
        <button
          type="button"
          @click="switchMode('register')"
          class="py-2 rounded-xl text-sm font-bold transition"
          :class="mode === 'register' ? 'bg-white dark:bg-stone-800 text-brand-600 shadow-xs' : 'text-stone-500 hover:text-stone-800 dark:hover:text-stone-200'"
        >
          {{ ui.t('register') }}
        </button>
      </div>

      <!-- Mode 1: Email & Password Login -->
      <form v-if="mode === 'login'" @submit.prevent="handleLogin" class="space-y-4">
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">Email</label>
          <div class="relative">
            <Mail class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              v-model="loginForm.email"
              type="email"
              required
              autocomplete="email"
              placeholder="example@gmail.com"
              class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('password') }}</label>
          <div class="relative">
            <Lock class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              v-model="loginForm.password"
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

        <p v-if="error" class="text-xs text-red-500 font-medium">{{ error }}</p>

        <button
          type="submit"
          :disabled="auth.loading"
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-bold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
        >
          <LogIn class="w-4 h-4" />
          <span>{{ auth.loading ? '...' : ui.t('login') }}</span>
        </button>

        <!-- Optional Email OTP Mode (auto-enabled when SMTP/Resend is configured) -->
        <button
          v-if="otpEnabled"
          type="button"
          @click="switchMode('otp')"
          class="w-full py-2.5 rounded-xl border border-cream-300 dark:border-stone-700 hover:bg-cream-50 dark:hover:bg-stone-800 text-xs font-semibold text-stone-600 dark:text-stone-300 flex items-center justify-center gap-2 transition"
        >
          <KeyRound class="w-3.5 h-3.5 text-brand-600" />
          <span>{{ ui.t('sendCode') }} (Email OTP)</span>
        </button>
      </form>

      <!-- Mode 2: Register New Account -->
      <form v-else-if="mode === 'register'" @submit.prevent="handleRegister" class="space-y-3.5">
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('fullName') }} *</label>
          <input
            v-model="regForm.full_name"
            type="text"
            required
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">Email *</label>
          <input
            v-model="regForm.email"
            type="email"
            required
            autocomplete="email"
            placeholder="example@gmail.com"
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('phone') }}</label>
          <input
            v-model="regForm.phone"
            type="tel"
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('passwordMin') }} *</label>
          <input
            v-model="regForm.password"
            type="password"
            minlength="6"
            required
            autocomplete="new-password"
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">
            {{ ui.lang === 'vi' ? 'Nhập lại mật khẩu' : ui.lang === 'en' ? 'Confirm Password' : '確認密碼' }} *
          </label>
          <input
            v-model="regForm.confirm_password"
            type="password"
            minlength="6"
            required
            autocomplete="new-password"
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>

        <p v-if="error" class="text-xs text-red-500 font-medium">{{ error }}</p>

        <button
          type="submit"
          :disabled="auth.loading"
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-bold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
        >
          <UserPlus class="w-4 h-4" />
          <span>{{ auth.loading ? '...' : ui.t('register') }}</span>
        </button>
      </form>

      <!-- Mode 3: Email OTP Verification -->
      <div v-else class="space-y-4">
        <form v-if="otpStep === 1" @submit.prevent="handleRequestOTP" class="space-y-4">
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1.5">Email</label>
            <input
              v-model="otpEmail"
              type="email"
              required
              placeholder="example@gmail.com"
              class="w-full px-4 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
            />
          </div>
          <p v-if="error" class="text-xs text-red-500 font-medium">{{ error }}</p>
          <button
            type="submit"
            :disabled="auth.loading"
            class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-bold"
          >
            {{ auth.loading ? '...' : ui.t('sendCode') }}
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

        <button type="button" @click="switchMode('login')" class="w-full text-center text-xs text-stone-500 hover:text-brand-600 font-medium">
          ← {{ ui.t('login') }} ({{ ui.t('password') }})
        </button>
      </div>

      <!-- Security Footer -->
      <div class="mt-6 pt-4 border-t border-cream-200 dark:border-stone-800 flex items-center justify-center gap-1.5 text-[11px] text-stone-400">
        <ShieldCheck class="w-3.5 h-3.5 text-emerald-500" />
        <span>{{ ui.t('sslBadge') }} • 30-day session</span>
      </div>
    </div>
  </div>
</template>
