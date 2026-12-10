<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { UserPlus } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()

const form = ref({
  full_name: '',
  email: '',
  phone: '',
  address: '',
  password: '',
})
const error = ref('')

async function handleSubmit() {
  error.value = ''
  try {
    await auth.register(form.value)
    ui.notify(ui.lang === 'vi' ? 'Tạo tài khoản thành công!' : '帳號註冊成功！')
    router.push('/')
  } catch (err) {
    error.value = err.message
  }
}
</script>

<template>
  <div class="max-w-md mx-auto px-4 py-10">
    <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 sm:p-8 shadow-xl">
      <div class="text-center mb-6">
        <h1 class="text-2xl font-extrabold">{{ ui.t('register') }}</h1>
        <p class="text-sm text-stone-500 mt-1">
          {{ ui.lang === 'vi' ? 'Tạo tài khoản để theo dõi đơn hàng & nhận ưu đãi' : '註冊會員追蹤訂單並享專屬優惠' }}
        </p>
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-3.5">
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('fullName') }} *</label>
          <input
            v-model="form.full_name"
            type="text"
            required
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">Email *</label>
          <input
            v-model="form.email"
            type="email"
            required
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('phone') }}</label>
          <input
            v-model="form.phone"
            type="tel"
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('address') }}</label>
          <input
            v-model="form.address"
            type="text"
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.lang === 'vi' ? 'Mật khẩu (tối thiểu 6 ký tự)' : '密碼（至少 6 碼）' }} *</label>
          <input
            v-model="form.password"
            type="password"
            minlength="6"
            required
            class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
          />
        </div>

        <p v-if="error" class="text-xs text-red-500 font-medium">{{ error }}</p>

        <button
          type="submit"
          :disabled="auth.loading"
          class="w-full py-3 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-bold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
        >
          <UserPlus class="w-4 h-4" />
          <span>{{ auth.loading ? '...' : ui.t('register') }}</span>
        </button>
      </form>

      <p class="text-center text-sm text-stone-500 mt-5">
        {{ ui.lang === 'vi' ? 'Đã có tài khoản?' : '已經有帳號？' }}
        <RouterLink to="/login" class="text-brand-600 font-bold hover:underline">{{ ui.t('login') }}</RouterLink>
      </p>
    </div>
  </div>
</template>
