<script setup>
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Eye, EyeOff, LogIn } from 'lucide-vue-next'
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
    ui.notify(`${ui.lang === 'vi' ? 'Chào mừng trở lại' : '歡迎回來'}, ${user.full_name}!`)
    const redirect = route.query.redirect || (['admin', 'staff'].includes(user.role) ? '/admin' : '/')
    router.push(redirect)
  } catch (err) {
    error.value = err.message
  }
}

function quickFill(e, p) {
  email.value = e
  password.value = p
}
</script>

<template>
  <div class="max-w-md mx-auto px-4 py-12">
    <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 sm:p-8 shadow-xl">
      <div class="text-center mb-6">
        <div class="w-12 h-12 rounded-2xl bg-brand-600 text-white flex items-center justify-center mx-auto mb-3 text-xl shadow-md">
          🇻🇳
        </div>
        <h1 class="text-2xl font-extrabold">{{ ui.t('login') }}</h1>
        <p class="text-sm text-stone-500 mt-1">Alan Shop — 艾倫專業越南代購</p>
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-4">
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1.5">Email</label>
          <input
            v-model="email"
            type="email"
            required
            placeholder="you@example.com"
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

        <p v-if="error" class="text-xs text-red-500 font-medium">{{ error }}</p>

        <button
          type="submit"
          :disabled="auth.loading"
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-bold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
        >
          <LogIn class="w-4 h-4" />
          <span>{{ auth.loading ? '...' : ui.t('login') }}</span>
        </button>
      </form>

      <!-- Demo RBAC Accounts -->
      <div class="mt-6 pt-5 border-t border-cream-200 dark:border-stone-800">
        <p class="text-xs font-semibold text-stone-500 mb-2.5 text-center">
          {{ ui.lang === 'vi' ? 'Tài khoản demo phân quyền (click để điền nhanh):' : '測試權限帳號（點擊快速帶入）：' }}
        </p>
        <div class="grid grid-cols-3 gap-2 text-xs">
          <button
            type="button"
            @click="quickFill('admin@alanshop.com', 'Admin@123')"
            class="py-2 px-2 rounded-xl bg-amber-50 dark:bg-amber-900/25 text-amber-700 dark:text-amber-300 font-bold border border-amber-200 dark:border-amber-800 hover:opacity-85"
          >
            Admin
          </button>
          <button
            type="button"
            @click="quickFill('staff@alanshop.com', 'Staff@123')"
            class="py-2 px-2 rounded-xl bg-sky-50 dark:bg-sky-900/25 text-sky-700 dark:text-sky-300 font-bold border border-sky-200 dark:border-sky-800 hover:opacity-85"
          >
            Staff
          </button>
          <button
            type="button"
            @click="quickFill('customer@alanshop.com', 'Customer@123')"
            class="py-2 px-2 rounded-xl bg-emerald-50 dark:bg-emerald-900/25 text-emerald-700 dark:text-emerald-300 font-bold border border-emerald-200 dark:border-emerald-800 hover:opacity-85"
          >
            Customer
          </button>
        </div>
      </div>

      <p class="text-center text-sm text-stone-500 mt-5">
        {{ ui.lang === 'vi' ? 'Chưa có tài khoản?' : '還沒有帳號？' }}
        <RouterLink to="/register" class="text-brand-600 font-bold hover:underline">{{ ui.t('register') }}</RouterLink>
      </p>
    </div>
  </div>
</template>
