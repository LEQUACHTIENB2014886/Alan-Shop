<script setup>
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Eye, EyeOff, LogIn, ShieldCheck } from 'lucide-vue-next'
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

async function handleSubmit() {
  error.value = ''
  try {
    const user = await auth.login(email.value, password.value)
    ui.notify(`${ui.t('welcomeBack')}, ${user.full_name}!`)
    const redirect = route.query.redirect || '/'
    router.push(redirect)
  } catch (err) {
    error.value = err.message
  }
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
          {{ ui.t('loginSub') }}
        </p>
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-4">
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">Email</label>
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
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('password') }}</label>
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
        <span>{{ ui.t('sslBadge') }}</span>
      </div>

      <p class="text-center text-sm text-stone-500 mt-5 pt-4 border-t border-cream-200 dark:border-stone-800">
        {{ ui.t('noAccount') }}
        <RouterLink to="/register" class="text-brand-600 font-bold hover:underline">{{ ui.t('register') }}</RouterLink>
      </p>
    </div>
  </div>
</template>
