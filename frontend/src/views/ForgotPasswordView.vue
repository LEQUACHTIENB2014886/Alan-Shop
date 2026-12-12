<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Mail, KeyRound, Lock, Eye, EyeOff, ArrowLeft, RefreshCw, CheckCircle2 } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const ui = useUiStore()

const step = ref(1) // 1: enter email, 2: enter 6-digit code + new password
const email = ref('')
const code = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const showPw = ref(false)
const loading = ref(false)
const error = ref('')
const infoMsg = ref('')
const cooldown = ref(0)
let timer = null

function startCooldown() {
  cooldown.value = 60
  clearInterval(timer)
  timer = setInterval(() => {
    cooldown.value--
    if (cooldown.value <= 0) clearInterval(timer)
  }, 1000)
}

async function handleSendResetEmail() {
  error.value = ''
  infoMsg.value = ''
  loading.value = true
  try {
    const res = await api.forgotPassword(email.value.trim())
    step.value = 2
    startCooldown()
    infoMsg.value = res.dev_code ? `Dev Code: ${res.dev_code}` : res.message
    ui.notify(ui.lang === 'vi' ? 'Đã gửi mã khôi phục về Email!' : ui.lang === 'en' ? 'Reset code sent to your email!' : '重設驗證碼已寄出！')
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

async function handleResetPassword() {
  error.value = ''
  const cleanCode = code.value.replace(/\D/g, '').slice(0, 6)
  if (cleanCode.length !== 6) {
    error.value = ui.t('otpMustBe6')
    return
  }
  if (newPassword.value.length < 6) {
    error.value = ui.lang === 'vi' ? 'Mật khẩu mới cần ít nhất 6 ký tự' : ui.lang === 'en' ? 'Password must be at least 6 characters' : '新密碼至少需要 6 個字元'
    return
  }
  if (newPassword.value !== confirmPassword.value) {
    error.value = ui.lang === 'vi' ? 'Mật khẩu nhập lại không khớp' : ui.lang === 'en' ? 'Passwords do not match' : '兩次輸入的密碼不一致'
    return
  }

  try {
    await auth.resetPassword(email.value.trim(), cleanCode, newPassword.value)
    ui.notify(ui.lang === 'vi' ? 'Đặt lại mật khẩu thành công!' : ui.lang === 'en' ? 'Password reset successfully!' : '密碼重設成功！')
    router.push('/')
  } catch (err) {
    error.value = err.message
  }
}

onMounted(() => {
  const qEmail = String(route.query.email || '').trim()
  const qCode = String(route.query.code || '').replace(/\D/g, '').slice(0, 6)
  if (qEmail) {
    email.value = qEmail
  }
  if (qEmail && qCode.length === 6) {
    code.value = qCode
    step.value = 2
  }
})

onUnmounted(() => clearInterval(timer))
</script>

<template>
  <div class="max-w-md mx-auto px-4 py-10 sm:py-12">
    <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 sm:p-8 shadow-xl">
      <div class="text-center mb-6">
        <div class="w-12 h-12 rounded-2xl bg-brand-50 dark:bg-brand-900/30 text-brand-600 flex items-center justify-center mx-auto mb-3">
          <KeyRound class="w-6 h-6" />
        </div>
        <h1 class="text-2xl font-extrabold">
          {{ ui.lang === 'vi' ? 'Quên mật khẩu' : ui.lang === 'en' ? 'Reset Password' : '忘記密碼' }}
        </h1>
        <p class="text-sm text-stone-500 mt-1">
          {{
            step === 1
              ? (ui.lang === 'vi' ? 'Nhập email tài khoản để nhận mã xác nhận đặt lại mật khẩu' : ui.lang === 'en' ? 'Enter your account email to receive a 6-digit reset code' : '請輸入帳號信箱以接收 6 位數重設驗證碼')
              : (ui.lang === 'vi' ? `Nhập mã 6 số đã gửi đến ${email} và mật khẩu mới` : ui.lang === 'en' ? `Enter the 6-digit code sent to ${email} and your new password` : `請輸入寄至 ${email} 的驗證碼與新密碼`)
          }}
        </p>
      </div>

      <!-- Step 1: Request Reset Email -->
      <form v-if="step === 1" @submit.prevent="handleSendResetEmail" class="space-y-4">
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

        <p v-if="error" class="text-xs text-red-500 font-medium leading-relaxed">{{ error }}</p>

        <button
          type="submit"
          :disabled="loading"
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-bold shadow-lg shadow-brand-600/20 transition"
        >
          {{ loading ? '...' : (ui.lang === 'vi' ? 'Gửi mã khôi phục về Email' : ui.lang === 'en' ? 'Send Reset Code' : '發送重設驗證碼') }}
        </button>
      </form>

      <!-- Step 2: Enter Code + New Password -->
      <form v-else @submit.prevent="handleResetPassword" class="space-y-4">
        <p v-if="infoMsg" class="text-xs text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-900/20 px-3 py-2 rounded-xl flex items-center gap-2">
          <CheckCircle2 class="w-4 h-4 shrink-0" />
          <span>{{ infoMsg }}</span>
        </p>

        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('otpCodeLabel') }}</label>
          <input
            v-model="code"
            type="text"
            inputmode="numeric"
            maxlength="6"
            required
            placeholder="000000"
            class="w-full px-4 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-center text-lg font-mono font-extrabold tracking-[0.5em] focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>

        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('newPassword') }}</label>
          <div class="relative">
            <Lock class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              v-model="newPassword"
              :type="showPw ? 'text' : 'password'"
              minlength="6"
              required
              autocomplete="new-password"
              placeholder="••••••••"
              class="w-full pl-10 pr-10 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
            />
            <button type="button" @click="showPw = !showPw" class="absolute right-3 top-1/2 -translate-y-1/2 text-stone-400">
              <EyeOff v-if="showPw" class="w-4 h-4" />
              <Eye v-else class="w-4 h-4" />
            </button>
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">
            {{ ui.lang === 'vi' ? 'Nhập lại mật khẩu mới' : ui.lang === 'en' ? 'Confirm New Password' : '確認新密碼' }}
          </label>
          <input
            v-model="confirmPassword"
            :type="showPw ? 'text' : 'password'"
            minlength="6"
            required
            autocomplete="new-password"
            placeholder="••••••••"
            class="w-full px-4 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>

        <p v-if="error" class="text-xs text-red-500 font-medium">{{ error }}</p>

        <button
          type="submit"
          :disabled="auth.loading"
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-bold shadow-lg shadow-brand-600/20 transition"
        >
          {{ auth.loading ? '...' : (ui.lang === 'vi' ? 'Đặt lại mật khẩu' : ui.lang === 'en' ? 'Reset Password' : '確認重設密碼') }}
        </button>

        <div class="flex items-center justify-between text-xs pt-1">
          <button type="button" @click="step = 1; error = ''" class="text-stone-500 flex items-center gap-1">
            <ArrowLeft class="w-3.5 h-3.5" /> {{ ui.t('changeEmail') }}
          </button>
          <button
            type="button"
            :disabled="cooldown > 0 || loading"
            @click="handleSendResetEmail"
            class="text-brand-600 font-bold disabled:opacity-40 flex items-center gap-1"
          >
            <RefreshCw class="w-3.5 h-3.5" />
            {{ cooldown > 0 ? ui.t('resendIn', { secs: cooldown }) : ui.t('resendCode') }}
          </button>
        </div>
      </form>

      <div class="mt-6 pt-4 border-t border-cream-200 dark:border-stone-800 text-center">
        <RouterLink to="/login" class="text-xs font-semibold text-stone-500 hover:text-brand-600 inline-flex items-center gap-1">
          <ArrowLeft class="w-3.5 h-3.5" />
          {{ ui.lang === 'vi' ? 'Quay lại đăng nhập' : ui.lang === 'en' ? 'Back to Sign In' : '返回登入' }}
        </RouterLink>
      </div>
    </div>
  </div>
</template>
