<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  Download,
  Trash2,
  Search,
  CheckCircle2,
  Clock,
  Phone,
  MapPin,
  MessageSquare,
  Truck,
  Copy,
  Package,
  User,
  RefreshCw,
} from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const auth = useAuthStore()
const ui = useUiStore()

const orders = ref([])
const loading = ref(true)
const statusFilter = ref('all')
const search = ref('')
const updatingId = ref(null)

async function load() {
  loading.value = true
  try {
    const res = await api.adminListOrders({ search: search.value })
    orders.value = res.orders || []
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    loading.value = false
  }
}

const filteredOrders = computed(() => {
  if (statusFilter.value === 'all') return orders.value
  return orders.value.filter((o) => o.status === statusFilter.value)
})

const counts = computed(() => {
  const c = { all: orders.value.length, pending: 0, confirmed: 0, shipping: 0, completed: 0, cancelled: 0 }
  for (const o of orders.value) {
    if (c[o.status] !== undefined) c[o.status]++
  }
  return c
})

function formatDateTime(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  return d.toLocaleString(ui.lang === 'zh' ? 'zh-TW' : ui.lang === 'en' ? 'en-US' : 'vi-VN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  })
}

function deliveryLabel(method) {
  const map = {
    home_delivery: { vi: 'Giao tận nhà', en: 'Home Delivery', zh: '宅配到府' },
    store_pickup: { vi: 'Nhận tại 7-11 / FamilyMart', en: 'Store Pickup (7-11)', zh: '超商取貨' },
    meetup: { vi: 'Gặp mặt trực tiếp', en: 'Local Meetup', zh: '面交自取' },
  }
  return map[method]?.[ui.lang] || method
}

function statusLabel(st) {
  const map = {
    pending: { vi: 'Chờ xác nhận', en: 'Pending', zh: '待確認' },
    confirmed: { vi: 'Đã xác nhận', en: 'Confirmed', zh: '已確認' },
    shipping: { vi: 'Đang giao hàng', en: 'Shipping', zh: '配送中' },
    completed: { vi: 'Hoàn tất', en: 'Completed', zh: '已完成' },
    cancelled: { vi: 'Đã hủy', en: 'Cancelled', zh: '已取消' },
  }
  return map[st]?.[ui.lang] || st
}

function statusBadgeClass(st) {
  switch (st) {
    case 'pending':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300'
    case 'confirmed':
      return 'bg-sky-100 text-sky-800 dark:bg-sky-900/40 dark:text-sky-300'
    case 'shipping':
      return 'bg-violet-100 text-violet-800 dark:bg-violet-900/40 dark:text-violet-300'
    case 'completed':
      return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300'
    default:
      return 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
  }
}

async function setStatus(order, nextStatus) {
  updatingId.value = order.id
  try {
    const res = await api.adminUpdateOrderStatus(order.id, { status: nextStatus })
    Object.assign(order, res.order)
    ui.notify(`${order.order_code} → ${statusLabel(nextStatus)}`)
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    updatingId.value = null
  }
}

async function removeOrder(id) {
  if (!confirm(ui.t('confirmDeleteOrder'))) return
  try {
    await api.adminDeleteOrder(id)
    ui.notify(ui.lang === 'vi' ? 'Đã xóa đơn hàng' : 'Order deleted')
    await load()
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

function copyOrder(o) {
  const lines = [
    `[${o.order_code}] (${formatDateTime(o.created_at)})`,
    `Khách hàng: ${o.customer_name} | SĐT: ${o.customer_phone}`,
    o.customer_contact ? `Liên hệ: ${o.customer_contact}` : '',
    `Giao hàng: ${deliveryLabel(o.delivery_method)} — ${o.shipping_address}`,
    `Sản phẩm: ${(o.items || []).map((i) => `${i.product_name} × ${i.quantity}`).join(', ')}`,
    `Tổng cộng: NT$${o.total.toLocaleString()}`,
    o.memo ? `Ghi chú: ${o.memo}` : '',
  ]
    .filter(Boolean)
    .join('\n')
  navigator.clipboard?.writeText(lines)
  ui.notify(ui.t('orderCopied'))
}

function exportCSV() {
  const header = ['OrderCode', 'CreatedAt', 'Customer', 'Phone', 'Contact', 'Delivery', 'Address', 'Status', 'Total', 'Memo', 'Items']
  const rows = filteredOrders.value.map((o) => [
    o.order_code,
    formatDateTime(o.created_at),
    o.customer_name,
    o.customer_phone,
    o.customer_contact || '',
    deliveryLabel(o.delivery_method),
    o.shipping_address,
    statusLabel(o.status),
    o.total,
    o.memo || '',
    (o.items || []).map((i) => `${i.product_name} x${i.quantity}`).join(' | '),
  ])
  const csv = '\ufeff' + [header, ...rows].map((r) => r.map((v) => `"${String(v ?? '').replace(/"/g, '""')}"`).join(',')).join('\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `alan-shop-orders-${new Date().toISOString().slice(0, 10)}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<template>
  <div class="space-y-5">
    <!-- Header -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-2xl font-extrabold">{{ ui.t('adminOrders') }} ({{ orders.length }})</h2>
        <p class="text-sm text-stone-500 mt-0.5">
          {{
            ui.lang === 'vi'
              ? 'Kiểm tra thông tin khách đặt hàng, thời gian đặt và bấm Xác nhận (Confirm) khi hoàn tất kiểm tra.'
              : ui.lang === 'en'
              ? 'Review incoming order details, timestamps, and click Confirm once verified.'
              : '查看訂單詳細資訊與下單時間，核對後點擊確認訂單。'
          }}
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button
          @click="load"
          class="p-2.5 rounded-xl bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-800 hover:bg-cream-50 dark:hover:bg-stone-800 transition"
          title="Refresh"
        >
          <RefreshCw class="w-4 h-4" :class="loading ? 'animate-spin' : ''" />
        </button>
        <button
          @click="exportCSV"
          class="px-4 py-2.5 rounded-xl bg-stone-900 dark:bg-white text-white dark:text-stone-900 text-sm font-bold flex items-center gap-2 hover:opacity-90 transition"
        >
          <Download class="w-4 h-4" /> Export CSV
        </button>
      </div>
    </div>

    <!-- Status Filter Pills -->
    <div class="flex gap-2 overflow-x-auto no-scrollbar pb-1">
      <button
        v-for="tab in [
          { id: 'all', label: ui.t('allCategories') },
          { id: 'pending', label: statusLabel('pending') },
          { id: 'confirmed', label: statusLabel('confirmed') },
          { id: 'shipping', label: statusLabel('shipping') },
          { id: 'completed', label: statusLabel('completed') },
          { id: 'cancelled', label: statusLabel('cancelled') },
        ]"
        :key="tab.id"
        @click="statusFilter = tab.id"
        class="shrink-0 px-3.5 py-2 rounded-full text-xs font-bold border transition flex items-center gap-1.5"
        :class="
          statusFilter === tab.id
            ? 'bg-brand-600 text-white border-brand-600'
            : 'bg-white dark:bg-stone-900 border-cream-300 dark:border-stone-800 text-stone-600 dark:text-stone-300 hover:border-brand-400'
        "
      >
        <span>{{ tab.label }}</span>
        <span
          class="px-1.5 py-0.5 rounded-full text-[10px]"
          :class="statusFilter === tab.id ? 'bg-white/20 text-white' : 'bg-cream-100 dark:bg-stone-800 text-stone-500'"
        >
          {{ counts[tab.id] }}
        </span>
      </button>
    </div>

    <!-- Search -->
    <div class="relative max-w-md">
      <Search class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
      <input
        v-model="search"
        @input="load"
        type="text"
        :placeholder="ui.lang === 'vi' ? 'Tìm theo mã đơn, tên khách hoặc SĐT...' : 'Search order code, name or phone...'"
        class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-800 text-sm focus:ring-2 focus:ring-brand-500 outline-none"
      />
    </div>

    <!-- Loading Skeleton -->
    <div v-if="loading" class="space-y-4">
      <div v-for="n in 3" :key="n" class="h-44 rounded-2xl shimmer"></div>
    </div>

    <!-- Empty State -->
    <div
      v-else-if="filteredOrders.length === 0"
      class="bg-white dark:bg-stone-900 rounded-3xl border border-cream-300 dark:border-stone-800 py-14 text-center text-stone-500"
    >
      <div class="text-4xl mb-2">📦</div>
      <p class="font-semibold">{{ ui.lang === 'vi' ? 'Chưa có đơn hàng nào ở mục này' : 'No orders found' }}</p>
    </div>

    <!-- Order Cards List (Full Details + Exact Timestamp + 1-Click Confirm) -->
    <div v-else class="space-y-4">
      <article
        v-for="o in filteredOrders"
        :key="o.id"
        class="bg-white dark:bg-stone-900 rounded-2xl border border-cream-300 dark:border-stone-800 overflow-hidden shadow-xs hover:shadow-md transition"
      >
        <!-- Top Header: Order Code + Exact Timestamp + Status Badge -->
        <div class="px-5 py-3.5 bg-cream-50/80 dark:bg-stone-950/60 border-b border-cream-200 dark:border-stone-800 flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-3">
            <span class="font-mono font-extrabold text-base text-brand-600 dark:text-brand-400">{{ o.order_code }}</span>
            <span class="inline-flex items-center gap-1.5 text-xs text-stone-500 font-medium">
              <Clock class="w-3.5 h-3.5 text-stone-400" />
              {{ formatDateTime(o.created_at) }}
            </span>
          </div>

          <div class="flex items-center gap-2">
            <span class="px-3 py-1 rounded-full text-xs font-bold" :class="statusBadgeClass(o.status)">
              {{ statusLabel(o.status) }}
            </span>
            <button
              @click="copyOrder(o)"
              class="p-1.5 rounded-lg border border-cream-300 dark:border-stone-700 hover:bg-cream-100 dark:hover:bg-stone-800 text-stone-500"
              :title="ui.t('copyOrder')"
            >
              <Copy class="w-3.5 h-3.5" />
            </button>
            <button
              v-if="auth.isAdmin"
              @click="removeOrder(o.id)"
              class="p-1.5 rounded-lg hover:bg-red-50 dark:hover:bg-red-900/30 text-red-500"
              title="Delete"
            >
              <Trash2 class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        <!-- Body: Customer Details + Order Items -->
        <div class="p-5 grid lg:grid-cols-12 gap-5">
          <!-- Customer Info -->
          <div class="lg:col-span-5 space-y-2.5 text-sm">
            <div class="flex items-center gap-2 font-bold text-stone-900 dark:text-stone-100">
              <User class="w-4 h-4 text-brand-600 shrink-0" />
              <span>{{ o.customer_name }}</span>
            </div>
            <div class="flex items-center gap-2 text-stone-600 dark:text-stone-300">
              <Phone class="w-4 h-4 text-stone-400 shrink-0" />
              <a :href="'tel:' + o.customer_phone" class="font-mono font-semibold hover:text-brand-600">{{ o.customer_phone }}</a>
              <span v-if="o.customer_contact" class="text-xs px-2 py-0.5 rounded-md bg-cream-100 dark:bg-stone-800 text-stone-600 dark:text-stone-300">
                {{ o.customer_contact }}
              </span>
            </div>
            <div class="flex items-start gap-2 text-stone-600 dark:text-stone-300">
              <Truck class="w-4 h-4 text-stone-400 shrink-0 mt-0.5" />
              <span class="font-medium">{{ deliveryLabel(o.delivery_method) }}</span>
            </div>
            <div class="flex items-start gap-2 text-stone-600 dark:text-stone-300">
              <MapPin class="w-4 h-4 text-stone-400 shrink-0 mt-0.5" />
              <span class="leading-snug">{{ o.shipping_address }}</span>
            </div>
            <div
              v-if="o.memo"
              class="flex items-start gap-2 p-2.5 rounded-xl bg-amber-50 dark:bg-amber-900/20 border border-amber-200/70 dark:border-amber-800/50 text-xs text-amber-900 dark:text-amber-200"
            >
              <MessageSquare class="w-3.5 h-3.5 shrink-0 mt-0.5" />
              <span><strong>{{ ui.t('memo') }}:</strong> {{ o.memo }}</span>
            </div>
          </div>

          <!-- Items Breakdown -->
          <div class="lg:col-span-7 flex flex-col justify-between bg-cream-50/60 dark:bg-stone-950/50 rounded-2xl p-4 border border-cream-200 dark:border-stone-800">
            <div class="space-y-2 text-sm">
              <div class="text-xs font-bold uppercase tracking-wider text-stone-400 flex items-center gap-1.5 mb-2">
                <Package class="w-3.5 h-3.5" />
                {{ ui.t('orderSummary') }} ({{ (o.items || []).length }})
              </div>
              <div
                v-for="it in o.items"
                :key="it.id"
                class="flex items-center justify-between gap-2 py-1 border-b border-cream-200/60 dark:border-stone-800/60 last:border-0"
              >
                <div class="min-w-0">
                  <span class="font-semibold">{{ it.product_name }}</span>
                  <span class="text-xs text-stone-500 ml-1.5">NT${{ it.unit_price.toLocaleString() }} × {{ it.quantity }}</span>
                </div>
                <span class="font-bold shrink-0">NT${{ it.subtotal.toLocaleString() }}</span>
              </div>
            </div>

            <div class="mt-3 pt-3 border-t border-cream-200 dark:border-stone-800 space-y-1 text-xs">
              <div class="flex justify-between text-stone-500">
                <span>{{ ui.t('shippingFee') }}</span>
                <span>{{ o.shipping_fee === 0 ? 'FREE' : `NT$${o.shipping_fee.toLocaleString()}` }}</span>
              </div>
              <div v-if="o.discount > 0" class="flex justify-between text-emerald-600 font-semibold">
                <span>{{ ui.t('discount') }} ({{ o.voucher_code }})</span>
                <span>-NT${{ o.discount.toLocaleString() }}</span>
              </div>
              <div class="flex justify-between text-base font-extrabold pt-1 text-stone-900 dark:text-white">
                <span>{{ ui.t('total') }}</span>
                <span class="text-brand-600 dark:text-brand-400">NT${{ o.total.toLocaleString() }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Bottom Action Bar: 1-Click Confirm / Progress + Status Selector -->
        <div class="px-5 py-3 bg-cream-50/40 dark:bg-stone-950/30 border-t border-cream-200 dark:border-stone-800 flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2">
            <!-- Primary 1-Click Confirm Button for Pending Orders -->
            <button
              v-if="o.status === 'pending'"
              @click="setStatus(o, 'confirmed')"
              :disabled="updatingId === o.id"
              class="px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white text-xs sm:text-sm font-bold flex items-center gap-1.5 shadow-sm transition"
            >
              <CheckCircle2 class="w-4 h-4" />
              <span>{{ ui.lang === 'vi' ? 'Xác nhận đơn (Confirm)' : ui.lang === 'en' ? 'Confirm Order' : '確認訂單' }}</span>
            </button>

            <button
              v-else-if="o.status === 'confirmed'"
              @click="setStatus(o, 'shipping')"
              :disabled="updatingId === o.id"
              class="px-4 py-2 rounded-xl bg-violet-600 hover:bg-violet-700 disabled:opacity-50 text-white text-xs sm:text-sm font-bold flex items-center gap-1.5 shadow-sm transition"
            >
              <Truck class="w-4 h-4" />
              <span>{{ ui.lang === 'vi' ? 'Chuyển sang Đang giao' : ui.lang === 'en' ? 'Mark as Shipping' : '標記配送中' }}</span>
            </button>

            <button
              v-else-if="o.status === 'shipping'"
              @click="setStatus(o, 'completed')"
              :disabled="updatingId === o.id"
              class="px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white text-xs sm:text-sm font-bold flex items-center gap-1.5 shadow-sm transition"
            >
              <CheckCircle2 class="w-4 h-4" />
              <span>{{ ui.lang === 'vi' ? 'Hoàn tất đơn hàng' : ui.lang === 'en' ? 'Mark Completed' : '完成訂單' }}</span>
            </button>
          </div>

          <div class="flex items-center gap-2 text-xs">
            <span class="text-stone-400 font-medium">{{ ui.lang === 'vi' ? 'Trạng thái:' : 'Status:' }}</span>
            <select
              :value="o.status"
              :disabled="updatingId === o.id"
              @change="setStatus(o, $event.target.value)"
              class="px-3 py-1.5 rounded-xl bg-white dark:bg-stone-800 border border-cream-300 dark:border-stone-700 font-bold"
            >
              <option value="pending">{{ statusLabel('pending') }}</option>
              <option value="confirmed">{{ statusLabel('confirmed') }}</option>
              <option value="shipping">{{ statusLabel('shipping') }}</option>
              <option value="completed">{{ statusLabel('completed') }}</option>
              <option value="cancelled">{{ statusLabel('cancelled') }}</option>
            </select>
          </div>
        </div>
      </article>
    </div>
  </div>
</template>
