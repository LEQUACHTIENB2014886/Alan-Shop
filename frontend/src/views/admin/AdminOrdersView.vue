<script setup>
import { ref, onMounted } from 'vue'
import { Download, Trash2, Search } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const auth = useAuthStore()
const ui = useUiStore()

const orders = ref([])
const statusFilter = ref('all')
const search = ref('')

async function load() {
  try {
    const res = await api.adminListOrders({ status: statusFilter.value, search: search.value })
    orders.value = res.orders || []
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

async function updateStatus(order, field, value) {
  try {
    const payload = { status: order.status, payment_status: order.payment_status, [field]: value }
    const res = await api.adminUpdateOrderStatus(order.id, payload)
    Object.assign(order, res.order)
    ui.notify(`Updated ${order.order_code}`)
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

async function removeOrder(id) {
  if (!confirm(ui.lang === 'vi' ? 'Xóa đơn hàng này?' : '確定刪除此訂單？')) return
  try {
    await api.adminDeleteOrder(id)
    ui.notify('Order deleted')
    await load()
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

function exportCSV() {
  const header = ['OrderCode', 'Date', 'Customer', 'Phone', 'Address', 'Payment', 'PayStatus', 'Status', 'Total', 'Items']
  const rows = orders.value.map((o) => [
    o.order_code,
    new Date(o.created_at).toISOString(),
    o.customer_name,
    o.customer_phone,
    o.shipping_address,
    o.payment_method,
    o.payment_status,
    o.status,
    o.total,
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
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-2xl font-extrabold">{{ ui.lang === 'vi' ? 'Quản lý đơn hàng' : '訂單管理' }} ({{ orders.length }})</h2>
      <button
        @click="exportCSV"
        class="px-4 py-2.5 rounded-xl bg-stone-900 dark:bg-white text-white dark:text-stone-900 text-sm font-bold flex items-center gap-2"
      >
        <Download class="w-4 h-4" /> Export CSV
      </button>
    </div>

    <div class="flex flex-wrap gap-3">
      <div class="relative flex-1 min-w-[220px] max-w-md">
        <Search class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
        <input
          v-model="search"
          @input="load"
          type="text"
          placeholder="Search order code or customer..."
          class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-800 text-sm"
        />
      </div>
      <select
        v-model="statusFilter"
        @change="load"
        class="px-3.5 py-2.5 rounded-xl bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-800 text-sm font-semibold"
      >
        <option value="all">All Status</option>
        <option value="pending">Pending</option>
        <option value="confirmed">Confirmed</option>
        <option value="shipping">Shipping</option>
        <option value="completed">Completed</option>
        <option value="cancelled">Cancelled</option>
      </select>
    </div>

    <div class="bg-white dark:bg-stone-900 rounded-2xl border border-cream-300 dark:border-stone-800 overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-cream-50 dark:bg-stone-950 text-xs text-stone-500 uppercase">
            <tr>
              <th class="px-4 py-3 text-left">Order</th>
              <th class="px-4 py-3 text-left">Customer</th>
              <th class="px-4 py-3 text-left">Items</th>
              <th class="px-4 py-3 text-left">Total</th>
              <th class="px-4 py-3 text-left">Payment</th>
              <th class="px-4 py-3 text-left">Status</th>
              <th v-if="auth.isAdmin" class="px-4 py-3 text-right">Del</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-cream-200 dark:divide-stone-800">
            <tr v-for="o in orders" :key="o.id">
              <td class="px-4 py-3 whitespace-nowrap">
                <div class="font-mono font-bold text-brand-600">{{ o.order_code }}</div>
                <div class="text-[11px] text-stone-400">{{ new Date(o.created_at).toLocaleString() }}</div>
              </td>
              <td class="px-4 py-3">
                <div class="font-semibold">{{ o.customer_name }}</div>
                <div class="text-xs text-stone-500">{{ o.customer_phone }}</div>
                <div class="text-xs text-stone-400 max-w-[200px] truncate">{{ o.shipping_address }}</div>
              </td>
              <td class="px-4 py-3">
                <div v-for="it in o.items" :key="it.id" class="text-xs">
                  {{ it.product_name }} × {{ it.quantity }}
                </div>
              </td>
              <td class="px-4 py-3 font-extrabold whitespace-nowrap">NT${{ o.total.toLocaleString() }}</td>
              <td class="px-4 py-3">
                <div class="text-[11px] text-stone-400 mb-1 uppercase">{{ o.payment_method }}</div>
                <select
                  :value="o.payment_status"
                  @change="updateStatus(o, 'payment_status', $event.target.value)"
                  class="px-2 py-1 rounded-lg bg-cream-50 dark:bg-stone-800 border border-cream-300 dark:border-stone-700 text-xs font-bold"
                >
                  <option value="unpaid">Unpaid</option>
                  <option value="paid">Paid</option>
                  <option value="refunded">Refunded</option>
                </select>
              </td>
              <td class="px-4 py-3">
                <select
                  :value="o.status"
                  @change="updateStatus(o, 'status', $event.target.value)"
                  class="px-2 py-1 rounded-lg bg-cream-50 dark:bg-stone-800 border border-cream-300 dark:border-stone-700 text-xs font-bold"
                >
                  <option value="pending">Pending</option>
                  <option value="confirmed">Confirmed</option>
                  <option value="shipping">Shipping</option>
                  <option value="completed">Completed</option>
                  <option value="cancelled">Cancelled</option>
                </select>
              </td>
              <td v-if="auth.isAdmin" class="px-4 py-3 text-right">
                <button @click="removeOrder(o.id)" class="p-2 rounded-lg hover:bg-red-50 dark:hover:bg-red-900/30 text-red-600">
                  <Trash2 class="w-4 h-4" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
