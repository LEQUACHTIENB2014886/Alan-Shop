<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { CheckCircle2, XCircle, Loader2, ArrowLeft, RefreshCw } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useUiStore } from '@/stores/ui'

const route = useRoute()
const ui = useUiStore()

const loading = ref(true)
const success = ref(false)
const message = ref('')
const order = ref(null)
const retrying = ref(false)

async function verify() {
  loading.value = true
  try {
    const search = window.location.search
    if (!search || !route.query.vnp_TxnRef) {
      success.value = false
      message.value = ui.lang === 'vi' ? 'Thiếu thông tin phản hồi từ VNPay' : 'Missing VNPay callback parameters'
      return
    }
    const res = await api.verifyVNPayReturn(search)
    success.value = !!res.success
    message.value = res.message || ''
    order.value = res.order || null
  } catch (err) {
    success.value = false
    message.value = err.message
  } finally {
    loading.value = false
  }
}

async function retryVNPay() {
  if (!order.value?.order_code) return
  retrying.value = true
  try {
    const res = await api.createVNPayURL(order.value.order_code, ui.lang === 'en' ? 'en' : 'vn')
    if (res.payment_url) {
      window.location.href = res.payment_url
    }
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    retrying.value = false
  }
}

onMounted(verify)
</script>

<template>
  <div class="max-w-xl mx-auto px-4 py-12">
    <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 sm:p-8 shadow-xl text-center">
      <div v-if="loading" class="py-10 flex flex-col items-center gap-3">
        <Loader2 class="w-10 h-10 text-brand-600 animate-spin" />
        <p class="text-sm font-medium text-stone-500">
          {{ ui.lang === 'vi' ? 'Đang xác thực giao dịch VNPay...' : ui.lang === 'en' ? 'Verifying VNPay transaction...' : '正在驗證 VNPay 交易...' }}
        </p>
      </div>

      <template v-else>
        <div
          class="w-16 h-16 rounded-full flex items-center justify-center mx-auto mb-4"
          :class="success ? 'bg-emerald-100 dark:bg-emerald-900/40 text-emerald-600' : 'bg-red-100 dark:bg-red-900/40 text-red-600'"
        >
          <CheckCircle2 v-if="success" class="w-9 h-9" />
          <XCircle v-else class="w-9 h-9" />
        </div>

        <h1 class="text-2xl font-extrabold">
          {{
            success
              ? (ui.lang === 'vi' ? 'Thanh toán VNPay thành công!' : ui.lang === 'en' ? 'VNPay Payment Successful!' : 'VNPay 付款成功！')
              : (ui.lang === 'vi' ? 'Thanh toán chưa hoàn tất' : ui.lang === 'en' ? 'Payment Not Completed' : '付款尚未完成')
          }}
        </h1>
        <p class="text-sm text-stone-500 mt-1.5">{{ message }}</p>

        <div v-if="order" class="mt-6 text-left bg-cream-50 dark:bg-stone-950 rounded-2xl p-4 text-sm space-y-2 border border-cream-200 dark:border-stone-800">
          <div class="flex justify-between">
            <span class="text-stone-500">{{ ui.t('yourOrderCode') }}</span>
            <span class="font-mono font-bold text-brand-600">{{ order.order_code }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-stone-500">{{ ui.t('total') }}</span>
            <span class="font-extrabold">NT${{ order.total.toLocaleString() }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-stone-500">Payment Status</span>
            <span
              class="px-2 py-0.5 rounded-full text-xs font-bold uppercase"
              :class="order.payment_status === 'paid' ? 'bg-emerald-100 text-emerald-700' : 'bg-amber-100 text-amber-700'"
            >
              {{ order.payment_status }}
            </span>
          </div>
        </div>

        <div class="mt-7 flex flex-col sm:flex-row gap-3">
          <button
            v-if="!success && order && order.payment_status !== 'paid'"
            @click="retryVNPay"
            :disabled="retrying"
            class="flex-1 py-3 px-4 rounded-xl bg-blue-600 hover:bg-blue-700 text-white font-bold flex items-center justify-center gap-2 transition"
          >
            <RefreshCw class="w-4 h-4" />
            <span>{{ ui.lang === 'vi' ? 'Thanh toán lại VNPay' : 'Retry VNPay' }}</span>
          </button>
          <RouterLink
            to="/"
            class="flex-1 py-3 px-4 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-semibold flex items-center justify-center gap-2 transition"
          >
            <ArrowLeft class="w-4 h-4" />
            <span>{{ ui.t('continueShopping') }}</span>
          </RouterLink>
        </div>
      </template>
    </div>
  </div>
</template>
