<script setup>
import { ref } from 'vue'
import { Search, PackageCheck } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useUiStore } from '@/stores/ui'

const ui = useUiStore()
const code = ref('')
const order = ref(null)
const error = ref('')
const loading = ref(false)

async function search() {
  if (!code.value.trim()) return
  loading.value = true
  error.value = ''
  order.value = null
  try {
    const res = await api.trackOrder(code.value.trim())
    order.value = res.order
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

const steps = ['pending', 'confirmed', 'shipping', 'completed']
function stepIndex(status) {
  return steps.indexOf(status)
}
</script>

<template>
  <div class="max-w-2xl mx-auto px-4 py-10">
    <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 sm:p-8 shadow-sm">
      <div class="flex items-center gap-3 mb-2">
        <PackageCheck class="w-7 h-7 text-brand-600" />
        <h1 class="text-2xl font-extrabold">{{ ui.t('trackOrder') }}</h1>
      </div>
      <p class="text-sm text-stone-500 mb-6">
        {{ ui.lang === 'vi' ? 'Nhập mã đơn hàng (VD: VN261210-1001) để kiểm tra trạng thái giao hàng.' : '請輸入訂單編號（例如 VN261210-1001）查詢配送進度。' }}
      </p>

      <form @submit.prevent="search" class="flex gap-2">
        <input
          v-model="code"
          type="text"
          placeholder="VN261210-1001"
          class="flex-1 px-4 py-3 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm font-mono uppercase focus:ring-2 focus:ring-brand-500 outline-none"
        />
        <button
          type="submit"
          :disabled="loading"
          class="px-5 py-3 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-semibold flex items-center gap-2 transition"
        >
          <Search class="w-4 h-4" />
          <span>{{ ui.lang === 'vi' ? 'Tra cứu' : '查詢' }}</span>
        </button>
      </form>

      <p v-if="error" class="mt-4 text-sm text-red-500 font-medium">{{ error }}</p>

      <div v-if="order" class="mt-8 space-y-5 border-t border-cream-200 dark:border-stone-800 pt-6">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <div class="text-xs text-stone-500">Order Code</div>
            <div class="font-mono font-extrabold text-lg text-brand-600">{{ order.order_code }}</div>
          </div>
          <div class="flex gap-2">
            <span class="px-3 py-1 rounded-full text-xs font-bold uppercase bg-brand-100 text-brand-700 dark:bg-brand-900/40 dark:text-brand-300">
              {{ order.status }}
            </span>
            <span class="px-3 py-1 rounded-full text-xs font-bold uppercase bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300">
              {{ order.payment_status }}
            </span>
          </div>
        </div>

        <!-- Status Stepper -->
        <div v-if="order.status !== 'cancelled'" class="grid grid-cols-4 gap-2 pt-2">
          <div v-for="(s, idx) in steps" :key="s" class="text-center">
            <div
              class="h-2 rounded-full mb-1.5 transition"
              :class="idx <= stepIndex(order.status) ? 'bg-brand-600' : 'bg-cream-200 dark:bg-stone-800'"
            ></div>
            <span class="text-[11px] font-semibold uppercase" :class="idx <= stepIndex(order.status) ? 'text-brand-600' : 'text-stone-400'">
              {{ s }}
            </span>
          </div>
        </div>

        <div class="text-sm space-y-1.5 bg-cream-50 dark:bg-stone-950 p-4 rounded-2xl">
          <div><strong>{{ ui.t('fullName') }}:</strong> {{ order.customer_name }}</div>
          <div><strong>{{ ui.t('address') }}:</strong> {{ order.shipping_address }}</div>
          <div><strong>{{ ui.t('total') }}:</strong> <span class="font-bold text-brand-600">NT${{ order.total.toLocaleString() }}</span></div>
        </div>

        <div class="space-y-2 text-sm">
          <div v-for="it in order.items" :key="it.id" class="flex justify-between py-1.5 border-b border-cream-200 dark:border-stone-800">
            <span>{{ it.product_name }} × {{ it.quantity }}</span>
            <span class="font-semibold">NT${{ it.subtotal.toLocaleString() }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
