<script setup>
import { ref, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Mail, KeyRound, ArrowLeft, ShieldCheck, RefreshCw } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const ui = useUiStore()

const step = ref(1) // 1: enter email, 2: enter 6-digit OTP
const email = ref('')
const code = ref('')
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

onUnmounted(() => clearInterval(timer))

async function handleRequestOTP() {
  error.value = ''
  infoMsg.value = ''
  try {
    const res = await auth.requestOTP(email.value.trim())
    step.value = 2
    startCooldown()
    if (res.dev_code) {
      infoMsg.value = `Dev OTP: ${res.dev_code}`
    } else {
      ui.notify(ui.t('otpSentToast'))
    }
  } catch (err) {
    error.value = err.message
  }
}

async function handleVerifyOTP() {
  error.value = ''
  const cleanCode = code.value.replace(/\D/g, '').slice(0, 6)
  if (cleanCode.length !== 6) {
    error.value = ui.t('otpMustBe6')
    return
  }
  try {
    const user = await auth.verifyOTP(email.value.trim(), cleanCode)
    ui.notify(`${ui.t('welcomeBack')}, ${user.full_name}!`)
    const redirect = route.query.redirect || '/'
    router.push(redirect)
  } catch (err) {
    error.value = err.message
  }
}

function goBackToEmail() {
  step.value = 1
  code.value = ''
  error.value = ''
  infoMsg.value = ''
}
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
          {{ step === 1 ? ui.t('otpLoginSub') : ui.t('otpSentTo', { email }) }}
        </p>
      </div>

      <!-- Step 1: Enter Email -->
      <form v-if="step === 1" @submit.prevent="handleRequestOTP" class="space-y-4">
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
              class="w-full pl-10 pr-4 py-3 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
            />
          </div>
        </div>

        <p v-if="error" class="text-xs text-red-500 font-medium leading-relaxed">{{ error }}</p>

        <button
          type="submit"
          :disabled="auth.loading"
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-bold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
        >
          <Mail class="w-4 h-4" />
          <span>{{ auth.loading ? '...' : ui.t('sendCode') }}</span>
        </button>
      </form>

      <!-- Step 2: Verify 6-Digit Email OTP -->
      <form v-else @submit.prevent="handleVerifyOTP" class="space-y-4">
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('otpCodeLabel') }}</label>
          <div class="relative">
            <KeyRound class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              v-model="code"
              type="text"
              inputmode="numeric"
              maxlength="6"
              required
              autofocus
              placeholder="000000"
              class="w-full pl-10 pr-4 py-3 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-center text-xl font-mono font-extrabold tracking-[0.5em] focus:ring-2 focus:ring-brand-500 outline-none"
            />
          </div>
          <p class="text-[11px] text-stone-400 mt-1.5 text-center">{{ ui.t('otpValid5Min') }}</p>
        </div>

        <p v-if="infoMsg" class="text-xs text-amber-600 dark:text-amber-400 font-mono text-center bg-amber-50 dark:bg-amber-900/20 py-2 px-3 rounded-xl">
          {{ infoMsg }}
        </p>
        <p v-if="error" class="text-xs text-red-500 font-medium text-center">{{ error }}</p>

        <button
          type="submit"
          :disabled="auth.loading"
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-bold shadow-lg shadow-brand-600/20 transition"
        >
          {{ auth.loading ? '...' : ui.t('verifyAndLogin') }}
        </button>

        <div class="flex items-center justify-between pt-2 text-xs">
          <button
            type="button"
            @click="goBackToEmail"
            class="text-stone-500 hover:text-stone-800 dark:hover:text-stone-200 flex items-center gap-1 font-medium"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            {{ ui.t('changeEmail') }}
          </button>

          <button
            type="button"
            :disabled="cooldown > 0 || auth.loading"
            @click="handleRequestOTP"
            class="text-brand-600 font-bold disabled:opacity-40 flex items-center gap-1"
          >
            <RefreshCw class="w-3.5 h-3.5" />
            <span v-if="cooldown > 0">{{ ui.t('resendIn', { secs: cooldown }) }}</span>
            <span v-else>{{ ui.t('resendCode') }}</span>
          </button>
        </div>
      </form>

      <div class="mt-6 pt-4 border-t border-cream-200 dark:border-stone-800 flex items-center justify-center gap-1.5 text-[11px] text-stone-400">
        <ShieldCheck class="w-3.5 h-3.5 text-emerald-500" />
        <span>{{ ui.t('otpSecurityBadge') }}</span>
      </div>
    </div>
  </div>
</template>
