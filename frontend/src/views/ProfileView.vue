<script setup>
import { ref, onMounted } from 'vue'
import { User, Package, KeyRound, Save } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const auth = useAuthStore()
const ui = useUiStore()

const tab = ref('orders')
const orders = ref([])
const loadingOrders = ref(true)

const profileForm = ref({
  full_name: auth.user?.full_name || '',
  phone: auth.user?.phone || '',
  address: auth.user?.address || '',
})

const pwForm = ref({ current_password: '', new_password: '', confirm_password: '' })
const showPw = ref(false)
const savingPw = ref(false)

async function saveProfile() {
  try {
    await auth.updateProfile(profileForm.value)
    ui.notify(ui.t('profileUpdated'))
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

async function changePw() {
  if (pwForm.value.new_password !== pwForm.value.confirm_password) {
    ui.notify(ui.lang === 'vi' ? 'Mật khẩu mới nhập lại không khớp' : ui.lang === 'en' ? 'Passwords do not match' : '兩次輸入的新密碼不一致', 'error')
    return
  }
  savingPw.value = true
  try {
    await auth.changePassword(pwForm.value.current_password, pwForm.value.new_password)
    pwForm.value = { current_password: '', new_password: '', confirm_password: '' }
    ui.notify(ui.t('passwordUpdated'))
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    savingPw.value = false
  }
}

onMounted(async () => {
  try {
    const res = await api.myOrders()
    orders.value = res.orders || []
  } catch {}
  loadingOrders.value = false
})
</script>

<template>
  <div class="max-w-5xl mx-auto px-4 sm:px-6 py-8">
    <!-- User Header -->
    <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 mb-6 flex flex-wrap items-center justify-between gap-4">
      <div class="flex items-center gap-4">
        <div class="w-14 h-14 rounded-2xl bg-brand-600 text-white font-extrabold text-xl flex items-center justify-center uppercase">
          {{ auth.user?.full_name?.slice(0, 1) }}
        </div>
        <div>
          <h1 class="text-xl font-extrabold">{{ auth.user?.full_name }}</h1>
          <p class="text-sm text-stone-500">{{ auth.user?.email }}</p>
        </div>
      </div>
      <RouterLink
        v-if="auth.canAccessAdmin"
        to="/admin"
        class="px-4 py-2 rounded-xl text-xs font-bold uppercase tracking-wider bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-800 hover:bg-amber-100 transition"
      >
        🛡️ {{ ui.t('adminPanel') }}
      </RouterLink>
    </div>

    <!-- Tabs -->
    <div class="flex gap-2 mb-6 overflow-x-auto no-scrollbar">
      <button
        @click="tab = 'orders'"
        class="px-4 py-2.5 rounded-xl text-sm font-semibold flex items-center gap-2 border transition shrink-0"
        :class="tab === 'orders' ? 'bg-brand-600 text-white border-brand-600' : 'bg-white dark:bg-stone-900 border-cream-300 dark:border-stone-800'"
      >
        <Package class="w-4 h-4" />
        {{ ui.t('myOrders') }} ({{ orders.length }})
      </button>
      <button
        @click="tab = 'profile'"
        class="px-4 py-2.5 rounded-xl text-sm font-semibold flex items-center gap-2 border transition shrink-0"
        :class="tab === 'profile' ? 'bg-brand-600 text-white border-brand-600' : 'bg-white dark:bg-stone-900 border-cream-300 dark:border-stone-800'"
      >
        <User class="w-4 h-4" />
        {{ ui.t('personalInfo') }}
      </button>
      <button
        @click="tab = 'security'"
        class="px-4 py-2.5 rounded-xl text-sm font-semibold flex items-center gap-2 border transition shrink-0"
        :class="tab === 'security' ? 'bg-brand-600 text-white border-brand-600' : 'bg-white dark:bg-stone-900 border-cream-300 dark:border-stone-800'"
      >
        <KeyRound class="w-4 h-4" />
        {{ ui.t('changePassword') }}
      </button>
    </div>

    <!-- Orders Tab -->
    <div v-if="tab === 'orders'" class="space-y-4">
      <div v-if="loadingOrders" class="text-center py-10 text-stone-500">Loading...</div>
      <div v-else-if="orders.length === 0" class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-10 text-center text-stone-500">
        {{ ui.t('noOrdersYet') }}
      </div>
      <div
        v-for="o in orders"
        :key="o.id"
        class="bg-white dark:bg-stone-900 rounded-2xl border border-cream-300 dark:border-stone-800 p-5"
      >
        <div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-cream-200 dark:border-stone-800">
          <div>
            <span class="font-mono font-bold text-brand-600">{{ o.order_code }}</span>
            <span class="text-xs text-stone-400 ml-2">{{ new Date(o.created_at).toLocaleString() }}</span>
          </div>
          <div class="flex gap-2 text-xs font-bold uppercase">
            <span class="px-2.5 py-1 rounded-full bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300">{{ o.status }}</span>
            <span class="px-2.5 py-1 rounded-full bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300">{{ o.payment_status }}</span>
          </div>
        </div>
        <div class="py-3 space-y-1.5 text-sm">
          <div v-for="it in o.items" :key="it.id" class="flex justify-between">
            <span>{{ it.product_name }} × {{ it.quantity }}</span>
            <span class="font-semibold">NT${{ it.subtotal.toLocaleString() }}</span>
          </div>
        </div>
        <div class="pt-3 border-t border-cream-200 dark:border-stone-800 flex justify-between items-center text-sm">
          <span class="text-stone-500">{{ o.shipping_address }}</span>
          <span class="text-base font-extrabold text-brand-600">NT${{ o.total.toLocaleString() }}</span>
        </div>
      </div>
    </div>

    <!-- Profile Tab -->
    <form
      v-else-if="tab === 'profile'"
      @submit.prevent="saveProfile"
      class="max-w-lg bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 space-y-4"
    >
      <div>
        <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('fullName') }}</label>
        <input v-model="profileForm.full_name" required class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm" />
      </div>
      <div>
        <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('phone') }}</label>
        <input v-model="profileForm.phone" class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm" />
      </div>
      <div>
        <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('address') }}</label>
        <input v-model="profileForm.address" class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm" />
      </div>
      <button type="submit" class="px-5 py-2.5 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-semibold flex items-center gap-2">
        <Save class="w-4 h-4" /> {{ ui.t('saveChanges') }}
      </button>
    </form>

    <!-- Security Tab -->
    <form
      v-else
      @submit.prevent="changePw"
      class="max-w-lg bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 space-y-4"
    >
      <div>
        <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('currentPassword') }}</label>
        <input v-model="pwForm.current_password" :type="showPw ? 'text' : 'password'" required class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm" />
      </div>
      <div>
        <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('newPassword') }}</label>
        <input v-model="pwForm.new_password" :type="showPw ? 'text' : 'password'" minlength="6" required class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm" />
      </div>
      <div>
        <label class="block text-xs font-semibold text-stone-500 mb-1">
          {{ ui.lang === 'vi' ? 'Nhập lại mật khẩu mới' : ui.lang === 'en' ? 'Confirm New Password' : '確認新密碼' }}
        </label>
        <input v-model="pwForm.confirm_password" :type="showPw ? 'text' : 'password'" minlength="6" required class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm" />
      </div>
      <label class="inline-flex items-center gap-2 text-xs text-stone-500 cursor-pointer">
        <input type="checkbox" v-model="showPw" class="accent-brand-600" />
        <span>{{ ui.lang === 'vi' ? 'Hiển thị mật khẩu' : ui.lang === 'en' ? 'Show passwords' : '顯示密碼' }}</span>
      </label>
      <div>
        <button type="submit" :disabled="savingPw" class="px-5 py-2.5 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-semibold transition">
          {{ savingPw ? '...' : ui.t('updatePassword') }}
        </button>
      </div>
    </form>
  </div>
</template>
