<script setup>
import { ref, computed, onMounted } from 'vue'
import { CheckCircle2, Tag, CreditCard, Truck, Copy, ArrowLeft, Building2, Wallet, Banknote } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useCartStore } from '@/stores/cart'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const cart = useCartStore()
const auth = useAuthStore()
const ui = useUiStore()

const form = ref({
  customer_name: auth.user?.full_name || '',
  customer_phone: auth.user?.phone || '',
  customer_contact: '',
  shipping_address: auth.user?.address || '',
  delivery_method: 'home_delivery',
  payment_method: 'bank_transfer',
  memo: '',
})

const voucherInput = ref('')
const appliedVoucher = ref(null)
const discount = ref(0)
const voucherError = ref('')
const submitting = ref(false)
const completedOrder = ref(null)
const availableVouchers = ref([])
const vnpayEnabled = ref(false)
const vndPerTwd = ref(800)

const shippingFee = computed(() => {
  if (cart.subtotal >= 1500 || form.value.delivery_method === 'meetup') return 0
  return form.value.delivery_method === 'store_pickup' ? 60 : 100
})

const grandTotal = computed(() => Math.max(0, cart.subtotal + shippingFee.value - discount.value))
const grandTotalVND = computed(() => Math.max(10000, grandTotal.value * vndPerTwd.value))

async function applyVoucher(codeOverride) {
  const code = (codeOverride ?? voucherInput.value).trim()
  if (!code) return
  voucherInput.value = code
  voucherError.value = ''
  try {
    const res = await api.validateVoucher(code, cart.subtotal, form.value.delivery_method)
    appliedVoucher.value = res.voucher
    discount.value = res.discount
    ui.notify(ui.t('voucherApplied', { code: res.voucher.code }))
  } catch (err) {
    appliedVoucher.value = null
    discount.value = 0
    voucherError.value = err.message
  }
}

async function submitOrder() {
  if (cart.items.length === 0) return
  if (!form.value.customer_name.trim() || !form.value.customer_phone.trim() || !form.value.shipping_address.trim()) {
    ui.notify(ui.t('fillRequiredShipping'), 'error')
    return
  }

  submitting.value = true
  try {
    const res = await api.createOrder({
      ...form.value,
      voucher_code: appliedVoucher.value?.code || '',
      items: cart.items.map((i) => ({ product_id: i.id, quantity: i.quantity })),
    })
    const createdOrder = res.order
    cart.clear()

    // If user chose VNPay, redirect straight to VNPay gateway
    if (form.value.payment_method === 'vnpay') {
      try {
        const payRes = await api.createVNPayURL(createdOrder.order_code, ui.lang === 'en' ? 'en' : 'vn')
        if (payRes.payment_url) {
          window.location.href = payRes.payment_url
          return
        }
      } catch (payErr) {
        ui.notify(payErr.message, 'error')
      }
    }

    completedOrder.value = createdOrder
    ui.notify(ui.t('orderSuccess'))
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    submitting.value = false
  }
}

function copyOrderSummary() {
  if (!completedOrder.value) return
  const o = completedOrder.value
  const lines = [
    `[Alan Shop] ${o.order_code}`,
    `Customer: ${o.customer_name} (${o.customer_phone})`,
    `Address: ${o.shipping_address}`,
    `Items: ${o.items.map((i) => `${i.product_name} × ${i.quantity}`).join(', ')}`,
    `Total: NT$${o.total.toLocaleString()}`,
  ].join('\n')
  navigator.clipboard?.writeText(lines)
  ui.notify(ui.t('orderCopied'))
}

onMounted(async () => {
  try {
    const [vData, pCfg] = await Promise.all([
      api.getVouchers().catch(() => ({})),
      api.paymentConfig().catch(() => ({})),
    ])
    availableVouchers.value = vData.vouchers || []
    vnpayEnabled.value = !!pCfg.vnpay_enabled
    if (pCfg.vnd_per_twd) vndPerTwd.value = pCfg.vnd_per_twd
  } catch {}
})
</script>

<template>
  <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
    <!-- Completed Order Confirmation -->
    <div
      v-if="completedOrder"
      class="max-w-2xl mx-auto bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-6 sm:p-8 shadow-xl"
    >
      <div class="text-center">
        <div class="w-16 h-16 rounded-full bg-emerald-100 dark:bg-emerald-900/40 text-emerald-600 dark:text-emerald-400 flex items-center justify-center mx-auto mb-4">
          <CheckCircle2 class="w-9 h-9" />
        </div>
        <h1 class="text-2xl sm:text-3xl font-extrabold">{{ ui.t('orderSuccess') }}</h1>
        <p class="text-stone-500 dark:text-stone-400 mt-1">
          {{ ui.t('yourOrderCode') }}:
          <span class="font-mono font-bold text-brand-600 dark:text-brand-400">{{ completedOrder.order_code }}</span>
        </p>
      </div>

      <!-- Bank Transfer Info Box -->
      <div
        v-if="completedOrder.payment_method === 'bank_transfer'"
        class="mt-6 p-4 rounded-2xl bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800 text-sm space-y-1.5"
      >
        <div class="font-bold text-amber-800 dark:text-amber-300">
          🏦 {{ ui.t('bankTransferInfo') }}
        </div>
        <div>Bank: <strong>CTBC Bank (822) / Vietcombank</strong></div>
        <div>Account: <strong class="font-mono">0822-1234-5678-9012</strong> (Alan Fang)</div>
        <div>
          {{ ui.t('transferRef') }}:
          <strong class="font-mono text-brand-700 dark:text-brand-300">{{ completedOrder.order_code }}</strong>
        </div>
        <div>
          {{ ui.t('transferAmount') }}:
          <strong class="text-brand-700 dark:text-brand-300">NT${{ completedOrder.total.toLocaleString() }}</strong>
        </div>
      </div>

      <div class="mt-6 border-t border-cream-200 dark:border-stone-800 pt-5 space-y-2 text-sm">
        <div v-for="it in completedOrder.items" :key="it.id" class="flex justify-between">
          <span>{{ it.product_name }} × {{ it.quantity }}</span>
          <span class="font-semibold">NT${{ it.subtotal.toLocaleString() }}</span>
        </div>
        <div class="flex justify-between text-stone-500 pt-2 border-t border-cream-200 dark:border-stone-800">
          <span>{{ ui.t('shippingFee') }}</span>
          <span>NT${{ completedOrder.shipping_fee.toLocaleString() }}</span>
        </div>
        <div v-if="completedOrder.discount > 0" class="flex justify-between text-emerald-600">
          <span>{{ ui.t('discount') }} ({{ completedOrder.voucher_code }})</span>
          <span>-NT${{ completedOrder.discount.toLocaleString() }}</span>
        </div>
        <div class="flex justify-between text-lg font-extrabold pt-2">
          <span>{{ ui.t('total') }}</span>
          <span class="text-brand-600">NT${{ completedOrder.total.toLocaleString() }}</span>
        </div>
      </div>

      <div class="mt-7 flex flex-col sm:flex-row gap-3">
        <button
          @click="copyOrderSummary"
          class="flex-1 py-3 px-4 rounded-xl border border-cream-300 dark:border-stone-700 font-semibold flex items-center justify-center gap-2 hover:bg-cream-100 dark:hover:bg-stone-800 transition"
        >
          <Copy class="w-4 h-4" />
          {{ ui.t('copyOrder') }}
        </button>
        <RouterLink
          to="/"
          class="flex-1 py-3 px-4 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-semibold text-center transition"
        >
          {{ ui.t('continueShopping') }}
        </RouterLink>
      </div>
    </div>

    <!-- Empty Cart State -->
    <div
      v-else-if="cart.items.length === 0"
      class="max-w-lg mx-auto text-center py-16 bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 px-6"
    >
      <div class="text-5xl mb-3">🛍️</div>
      <h2 class="text-xl font-bold">{{ ui.t('cartEmpty') }}</h2>
      <p class="text-stone-500 text-sm mt-1 mb-6">{{ ui.t('cartEmptySub') }}</p>
      <RouterLink
        to="/"
        class="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-brand-600 text-white font-semibold hover:bg-brand-700 transition"
      >
        <ArrowLeft class="w-4 h-4" />
        {{ ui.t('continueShopping') }}
      </RouterLink>
    </div>

    <!-- Checkout Form -->
    <div v-else>
      <div class="flex items-center gap-3 mb-6">
        <RouterLink to="/" class="p-2 rounded-xl border border-cream-300 dark:border-stone-800 hover:bg-white dark:hover:bg-stone-900">
          <ArrowLeft class="w-4 h-4" />
        </RouterLink>
        <h1 class="text-2xl sm:text-3xl font-extrabold">{{ ui.t('checkoutTitle') }}</h1>
      </div>

      <div class="grid lg:grid-cols-12 gap-6 items-start">
        <!-- Left Form -->
        <div class="lg:col-span-7 space-y-6">
          <!-- Shipping Info -->
          <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-5 sm:p-6">
            <h2 class="font-bold text-lg mb-4 flex items-center gap-2">
              <Truck class="w-5 h-5 text-brand-600" />
              {{ ui.t('shippingInfo') }}
            </h2>
            <div class="grid sm:grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('fullName') }} *</label>
                <input
                  v-model="form.customer_name"
                  type="text"
                  required
                  class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('phone') }} *</label>
                <input
                  v-model="form.customer_phone"
                  type="tel"
                  required
                  class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
                />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('contact') }}</label>
                <input
                  v-model="form.customer_contact"
                  type="text"
                  placeholder="LINE ID / Zalo"
                  class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
                />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('address') }} *</label>
                <input
                  v-model="form.shipping_address"
                  type="text"
                  required
                  class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
                />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-xs font-semibold text-stone-500 mb-1.5">{{ ui.t('memo') }}</label>
                <textarea
                  v-model="form.memo"
                  rows="2"
                  class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
                ></textarea>
              </div>
            </div>
          </div>

          <!-- Delivery & Payment -->
          <div class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-5 sm:p-6 space-y-6">
            <div>
              <h2 class="font-bold text-lg mb-3">{{ ui.t('deliveryMethod') }}</h2>
              <div class="grid sm:grid-cols-3 gap-2.5">
                <label
                  v-for="opt in [
                    { id: 'home_delivery', label: ui.t('homeDelivery') },
                    { id: 'store_pickup', label: ui.t('storePickup') },
                    { id: 'meetup', label: ui.t('meetup') },
                  ]"
                  :key="opt.id"
                  class="p-3.5 rounded-2xl border cursor-pointer transition text-sm font-medium flex items-start gap-2.5"
                  :class="
                    form.delivery_method === opt.id
                      ? 'border-brand-600 bg-brand-50/70 dark:bg-brand-900/20 text-brand-700 dark:text-brand-300'
                      : 'border-cream-300 dark:border-stone-700 hover:border-brand-300'
                  "
                >
                  <input type="radio" v-model="form.delivery_method" :value="opt.id" class="mt-0.5 accent-brand-600" />
                  <span>{{ opt.label }}</span>
                </label>
              </div>
            </div>

            <div>
              <h2 class="font-bold text-lg mb-3 flex items-center gap-2">
                <CreditCard class="w-5 h-5 text-brand-600" />
                {{ ui.t('paymentMethod') }}
              </h2>
              <div class="space-y-2.5">
                <label
                  class="flex items-center justify-between gap-3 p-3.5 rounded-2xl border cursor-pointer transition"
                  :class="form.payment_method === 'vnpay' ? 'border-brand-600 bg-brand-50/70 dark:bg-brand-900/20' : 'border-cream-300 dark:border-stone-700'"
                >
                  <div class="flex items-center gap-3">
                    <input type="radio" v-model="form.payment_method" value="vnpay" class="accent-brand-600" />
                    <span class="px-2 py-0.5 rounded-md bg-blue-600 text-white text-[11px] font-extrabold tracking-tight shrink-0">
                      VNPAY
                    </span>
                    <div>
                      <div class="text-sm font-semibold">
                        {{ ui.lang === 'vi' ? 'Thanh toán trực tuyến VNPay (ATM / QR / Visa)' : ui.lang === 'en' ? 'VNPay Online Payment (QR / ATM / Card)' : 'VNPay 線上支付（QR / 銀行卡）' }}
                      </div>
                      <div class="text-[11px] text-stone-500">
                        ≈ {{ grandTotalVND.toLocaleString() }} VND (1 NT$ ≈ {{ vndPerTwd }} VND)
                      </div>
                    </div>
                  </div>
                </label>
                <label
                  class="flex items-center gap-3 p-3.5 rounded-2xl border cursor-pointer transition"
                  :class="form.payment_method === 'bank_transfer' ? 'border-brand-600 bg-brand-50/70 dark:bg-brand-900/20' : 'border-cream-300 dark:border-stone-700'"
                >
                  <input type="radio" v-model="form.payment_method" value="bank_transfer" class="accent-brand-600" />
                  <Building2 class="w-5 h-5 text-brand-600 shrink-0" />
                  <span class="text-sm font-semibold">{{ ui.t('bankTransfer') }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-3.5 rounded-2xl border cursor-pointer transition"
                  :class="form.payment_method === 'cod' ? 'border-brand-600 bg-brand-50/70 dark:bg-brand-900/20' : 'border-cream-300 dark:border-stone-700'"
                >
                  <input type="radio" v-model="form.payment_method" value="cod" class="accent-brand-600" />
                  <Banknote class="w-5 h-5 text-emerald-600 shrink-0" />
                  <span class="text-sm font-semibold">{{ ui.t('cod') }}</span>
                </label>
                <label
                  class="flex items-center gap-3 p-3.5 rounded-2xl border cursor-pointer transition"
                  :class="form.payment_method === 'ewallet' ? 'border-brand-600 bg-brand-50/70 dark:bg-brand-900/20' : 'border-cream-300 dark:border-stone-700'"
                >
                  <input type="radio" v-model="form.payment_method" value="ewallet" class="accent-brand-600" />
                  <Wallet class="w-5 h-5 text-sky-600 shrink-0" />
                  <span class="text-sm font-semibold">{{ ui.t('ewallet') }}</span>
                </label>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Order Summary -->
        <div class="lg:col-span-5 bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 p-5 sm:p-6 lg:sticky lg:top-24 space-y-5">
          <h2 class="font-bold text-lg">{{ ui.t('orderSummary') }} ({{ cart.totalCount }})</h2>

          <div class="max-h-64 overflow-y-auto space-y-3 pr-1">
            <div v-for="item in cart.items" :key="item.id" class="flex items-center gap-3 text-sm">
              <div class="w-12 h-12 rounded-xl overflow-hidden bg-cream-100 dark:bg-stone-800 shrink-0 flex items-center justify-center">
                <img v-if="item.image_url" :src="item.image_url" :alt="item.name" class="w-full h-full object-cover" />
                <span v-else class="text-xl">{{ item.emoji }}</span>
              </div>
              <div class="flex-1 min-w-0">
                <div class="font-semibold truncate">{{ item.name }}</div>
                <div class="text-xs text-stone-500">NT${{ item.price.toLocaleString() }} × {{ item.quantity }}</div>
              </div>
              <div class="font-bold">NT${{ (item.price * item.quantity).toLocaleString() }}</div>
            </div>
          </div>

          <!-- Voucher Box -->
          <div class="pt-4 border-t border-cream-200 dark:border-stone-800">
            <label class="text-xs font-semibold text-stone-500 flex items-center gap-1 mb-2">
              <Tag class="w-3.5 h-3.5" /> {{ ui.t('voucherCode') }}
            </label>
            <div class="flex gap-2">
              <input
                v-model="voucherInput"
                type="text"
                placeholder="ALAN10 / FREESHIP"
                class="flex-1 px-3 py-2 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-sm uppercase"
              />
              <button
                @click="applyVoucher()"
                type="button"
                class="px-4 py-2 rounded-xl bg-stone-900 dark:bg-white text-white dark:text-stone-900 text-sm font-semibold hover:opacity-90"
              >
                {{ ui.t('apply') }}
              </button>
            </div>
            <p v-if="voucherError" class="text-xs text-red-500 mt-1.5">{{ voucherError }}</p>
            <div v-if="availableVouchers.length" class="flex flex-wrap gap-1.5 mt-2">
              <button
                v-for="v in availableVouchers"
                :key="v.code"
                type="button"
                @click="applyVoucher(v.code)"
                class="px-2.5 py-1 rounded-lg bg-brand-50 dark:bg-brand-900/30 text-brand-700 dark:text-brand-300 text-xs font-semibold hover:bg-brand-100 transition"
              >
                {{ v.code }}
              </button>
            </div>
          </div>

          <!-- Totals -->
          <div class="pt-4 border-t border-cream-200 dark:border-stone-800 space-y-2 text-sm">
            <div class="flex justify-between">
              <span class="text-stone-500">{{ ui.t('subtotal') }}</span>
              <span class="font-semibold">NT${{ cart.subtotal.toLocaleString() }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-stone-500">{{ ui.t('shippingFee') }}</span>
              <span class="font-semibold">{{ shippingFee === 0 ? 'FREE' : `NT$${shippingFee}` }}</span>
            </div>
            <div v-if="discount > 0" class="flex justify-between text-emerald-600 font-semibold">
              <span>{{ ui.t('discount') }} ({{ appliedVoucher?.code }})</span>
              <span>-NT${{ discount.toLocaleString() }}</span>
            </div>
            <div class="flex justify-between text-lg font-extrabold pt-3 border-t border-cream-200 dark:border-stone-800">
              <span>{{ ui.t('total') }}</span>
              <span class="text-brand-600 dark:text-brand-400">NT${{ grandTotal.toLocaleString() }}</span>
            </div>
          </div>

          <button
            @click="submitOrder"
            :disabled="submitting"
            class="w-full py-3.5 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-50 text-white font-bold shadow-lg shadow-brand-600/20 transition"
          >
            {{ submitting ? '...' : ui.t('placeOrder') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
