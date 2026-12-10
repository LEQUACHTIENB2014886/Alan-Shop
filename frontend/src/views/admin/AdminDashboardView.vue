<script setup>
import { ref, onMounted } from 'vue'
import { DollarSign, ShoppingBag, Clock, Package, Users, Database } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useUiStore } from '@/stores/ui'

const ui = useUiStore()
const stats = ref(null)
const loading = ref(true)

onMounted(async () => {
  try {
    stats.value = await api.adminDashboard()
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-2xl font-extrabold">{{ ui.lang === 'vi' ? 'Tổng quan kinh doanh' : '營運數據總覽' }}</h2>
        <p class="text-sm text-stone-500">{{ ui.lang === 'vi' ? 'Theo dõi doanh thu, đơn hàng và sản phẩm theo thời gian thực' : '即時追蹤營收、訂單與熱銷商品' }}</p>
      </div>
      <div
        v-if="stats"
        class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full text-xs font-bold border"
        :class="
          stats.database_backend === 'neon-postgresql'
            ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-900/30 dark:text-emerald-300 dark:border-emerald-800'
            : 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-900/30 dark:text-amber-300 dark:border-amber-800'
        "
      >
        <Database class="w-3.5 h-3.5" />
        DB: {{ stats.database_backend }}
      </div>
    </div>

    <div v-if="loading" class="grid grid-cols-2 lg:grid-cols-5 gap-4">
      <div v-for="n in 5" :key="n" class="h-28 rounded-2xl bg-white dark:bg-stone-900 animate-pulse"></div>
    </div>

    <template v-else-if="stats">
      <!-- KPI Cards -->
      <div class="grid grid-cols-2 lg:grid-cols-5 gap-4">
        <div class="bg-white dark:bg-stone-900 rounded-2xl p-5 border border-cream-300 dark:border-stone-800">
          <div class="flex items-center justify-between text-stone-500 text-xs font-semibold">
            <span>{{ ui.lang === 'vi' ? 'Doanh thu' : '總營收' }}</span>
            <DollarSign class="w-4 h-4 text-emerald-600" />
          </div>
          <div class="text-xl sm:text-2xl font-extrabold mt-2 text-brand-600">NT${{ stats.total_revenue.toLocaleString() }}</div>
        </div>
        <div class="bg-white dark:bg-stone-900 rounded-2xl p-5 border border-cream-300 dark:border-stone-800">
          <div class="flex items-center justify-between text-stone-500 text-xs font-semibold">
            <span>{{ ui.lang === 'vi' ? 'Tổng đơn hàng' : '總訂單數' }}</span>
            <ShoppingBag class="w-4 h-4 text-brand-600" />
          </div>
          <div class="text-2xl font-extrabold mt-2">{{ stats.total_orders }}</div>
        </div>
        <div class="bg-white dark:bg-stone-900 rounded-2xl p-5 border border-cream-300 dark:border-stone-800">
          <div class="flex items-center justify-between text-stone-500 text-xs font-semibold">
            <span>{{ ui.lang === 'vi' ? 'Chờ xử lý' : '待處理訂單' }}</span>
            <Clock class="w-4 h-4 text-amber-500" />
          </div>
          <div class="text-2xl font-extrabold mt-2 text-amber-600">{{ stats.pending_orders }}</div>
        </div>
        <div class="bg-white dark:bg-stone-900 rounded-2xl p-5 border border-cream-300 dark:border-stone-800">
          <div class="flex items-center justify-between text-stone-500 text-xs font-semibold">
            <span>{{ ui.lang === 'vi' ? 'Sản phẩm' : '商品總數' }}</span>
            <Package class="w-4 h-4 text-sky-600" />
          </div>
          <div class="text-2xl font-extrabold mt-2">{{ stats.total_products }}</div>
        </div>
        <div class="col-span-2 lg:col-span-1 bg-white dark:bg-stone-900 rounded-2xl p-5 border border-cream-300 dark:border-stone-800">
          <div class="flex items-center justify-between text-stone-500 text-xs font-semibold">
            <span>{{ ui.lang === 'vi' ? 'Thành viên' : '會員數' }}</span>
            <Users class="w-4 h-4 text-violet-600" />
          </div>
          <div class="text-2xl font-extrabold mt-2">{{ stats.total_users }}</div>
        </div>
      </div>

      <!-- Recent Orders & Top Products -->
      <div class="grid lg:grid-cols-12 gap-6">
        <div class="lg:col-span-7 bg-white dark:bg-stone-900 rounded-2xl border border-cream-300 dark:border-stone-800 p-5">
          <div class="flex items-center justify-between mb-4">
            <h3 class="font-bold">{{ ui.lang === 'vi' ? 'Đơn hàng gần đây' : '最新訂單' }}</h3>
            <RouterLink to="/admin/orders" class="text-xs font-bold text-brand-600 hover:underline">
              {{ ui.lang === 'vi' ? 'Xem tất cả →' : '查看全部 →' }}
            </RouterLink>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="text-left text-xs text-stone-500 border-b border-cream-200 dark:border-stone-800">
                  <th class="pb-2">Code</th>
                  <th class="pb-2">Customer</th>
                  <th class="pb-2">Total</th>
                  <th class="pb-2">Status</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-cream-200 dark:divide-stone-800">
                <tr v-for="o in stats.recent_orders" :key="o.id">
                  <td class="py-3 font-mono text-xs font-bold text-brand-600">{{ o.order_code }}</td>
                  <td class="py-3">{{ o.customer_name }}</td>
                  <td class="py-3 font-bold">NT${{ o.total.toLocaleString() }}</td>
                  <td class="py-3">
                    <span class="px-2 py-0.5 rounded-full text-[11px] font-bold uppercase bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300">
                      {{ o.status }}
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div class="lg:col-span-5 bg-white dark:bg-stone-900 rounded-2xl border border-cream-300 dark:border-stone-800 p-5">
          <h3 class="font-bold mb-4">{{ ui.lang === 'vi' ? 'Sản phẩm bán chạy' : '熱銷商品排行' }}</h3>
          <div class="space-y-3">
            <div v-for="p in stats.top_products" :key="p.id" class="flex items-center gap-3">
              <div class="w-10 h-10 rounded-xl overflow-hidden bg-cream-100 dark:bg-stone-800 flex items-center justify-center shrink-0">
                <img v-if="p.image_url" :src="p.image_url" :alt="p.name" class="w-full h-full object-cover" />
                <span v-else>{{ p.emoji }}</span>
              </div>
              <div class="flex-1 min-w-0">
                <div class="text-sm font-semibold truncate">{{ p.name }}</div>
                <div class="text-xs text-stone-500">NT${{ p.price.toLocaleString() }}</div>
              </div>
              <span class="px-2.5 py-1 rounded-lg bg-brand-50 dark:bg-brand-900/30 text-brand-700 dark:text-brand-300 text-xs font-bold">
                {{ p.sold_count }} sold
              </span>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
