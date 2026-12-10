<script setup>
import { ref, computed, onMounted } from 'vue'
import { Search, SlidersHorizontal, Sparkles, ShieldCheck, Truck, CreditCard } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useUiStore } from '@/stores/ui'
import { useCartStore } from '@/stores/cart'
import { categoryLabels } from '@/i18n/messages'
import ProductCard from '@/components/ProductCard.vue'
import ProductModal from '@/components/ProductModal.vue'

const ui = useUiStore()
const cart = useCartStore()

const products = ref([])
const loading = ref(true)
const selectedCategory = ref('all')
const searchQuery = ref('')
const sortBy = ref('default')
const selectedProduct = ref(null)

const categories = ['all', '堅果', '果乾', '糖果巧克力', '咖啡', '球鞋服飾', '新品推薦']

function getCatLabel(cat) {
  if (cat === 'all') return ui.t('allCategories')
  return categoryLabels[cat]?.[ui.lang] || cat
}

const filteredProducts = computed(() => {
  let list = [...products.value]
  if (selectedCategory.value !== 'all') {
    list = list.filter((p) => p.category === selectedCategory.value)
  }
  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    list = list.filter(
      (p) =>
        p.name.toLowerCase().includes(q) ||
        (p.spec || '').toLowerCase().includes(q) ||
        p.category.toLowerCase().includes(q)
    )
  }
  if (sortBy.value === 'price_asc') {
    list.sort((a, b) => (a.price || 999999) - (b.price || 999999))
  } else if (sortBy.value === 'price_desc') {
    list.sort((a, b) => b.price - a.price)
  } else if (sortBy.value === 'popular') {
    list.sort((a, b) => b.sold_count - a.sold_count)
  }
  return list
})

async function loadProducts() {
  loading.value = true
  try {
    const data = await api.getProducts()
    products.value = data.products || []
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    loading.value = false
  }
}

onMounted(loadProducts)
</script>

<template>
  <div>
    <!-- Hero Section -->
    <section class="relative overflow-hidden bg-gradient-to-br from-brand-700 via-brand-600 to-amber-700 text-white">
      <div class="absolute inset-0 opacity-15 pointer-events-none" style="background-image: radial-gradient(#fff 1px, transparent 1px); background-size: 24px 24px;"></div>
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12 sm:py-16 lg:py-20 relative">
        <div class="max-w-2xl">
          <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-white/15 backdrop-blur-xs text-xs sm:text-sm font-semibold mb-4 border border-white/20">
            <Sparkles class="w-3.5 h-3.5 text-gold-400" />
            {{ ui.t('heroBadge') }}
          </span>
          <h1 class="text-3xl sm:text-4xl lg:text-5xl font-extrabold tracking-tight leading-tight">
            {{ ui.t('heroTitle') }}
          </h1>
          <p class="mt-4 text-sm sm:text-base text-white/90 leading-relaxed max-w-xl">
            {{ ui.t('heroDesc') }}
          </p>
          <div class="mt-7 flex flex-wrap gap-3">
            <a
              href="#catalog"
              class="px-6 py-3 rounded-xl bg-white text-brand-700 font-bold text-sm sm:text-base shadow-lg hover:bg-cream-100 transition"
            >
              {{ ui.t('shopNow') }}
            </a>
            <RouterLink
              to="/track"
              class="px-5 py-3 rounded-xl bg-white/15 hover:bg-white/25 text-white font-semibold text-sm sm:text-base border border-white/25 transition"
            >
              {{ ui.t('trackOrder') }}
            </RouterLink>
          </div>
        </div>

        <!-- Trust Highlights -->
        <div class="mt-10 grid grid-cols-1 sm:grid-cols-3 gap-3 max-w-3xl">
          <div class="flex items-center gap-3 px-4 py-3 rounded-2xl bg-white/10 backdrop-blur-xs border border-white/15">
            <Truck class="w-5 h-5 text-gold-400 shrink-0" />
            <div class="text-xs sm:text-sm">
              <div class="font-bold">{{ ui.lang === 'vi' ? 'Giao hàng toàn quốc' : '全台宅配 / 超取' }}</div>
              <div class="text-white/75 text-xs">{{ ui.lang === 'vi' ? 'Freeship từ NT$1,500' : '滿 NT$1,500 免運' }}</div>
            </div>
          </div>
          <div class="flex items-center gap-3 px-4 py-3 rounded-2xl bg-white/10 backdrop-blur-xs border border-white/15">
            <CreditCard class="w-5 h-5 text-gold-400 shrink-0" />
            <div class="text-xs sm:text-sm">
              <div class="font-bold">{{ ui.lang === 'vi' ? 'Thanh toán linh hoạt' : '多元安全付款' }}</div>
              <div class="text-white/75 text-xs">{{ ui.lang === 'vi' ? 'Chuyển khoản, COD, Ví' : '轉帳、貨到付款、電子支付' }}</div>
            </div>
          </div>
          <div class="flex items-center gap-3 px-4 py-3 rounded-2xl bg-white/10 backdrop-blur-xs border border-white/15">
            <ShieldCheck class="w-5 h-5 text-gold-400 shrink-0" />
            <div class="text-xs sm:text-sm">
              <div class="font-bold">{{ ui.lang === 'vi' ? '100% Hàng chính hãng' : '100% 正品嚴選' }}</div>
              <div class="text-white/75 text-xs">{{ ui.lang === 'vi' ? 'Nhập trực tiếp Việt Nam' : '越南產地直接採購' }}</div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Catalog Section -->
    <section id="catalog" class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
      <!-- Search + Sort Toolbar -->
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-3 mb-5">
        <div class="relative flex-1 max-w-xl">
          <Search class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="ui.t('searchPlaceholder')"
            class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-800 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500"
          />
        </div>

        <div class="flex items-center gap-2">
          <SlidersHorizontal class="w-4 h-4 text-stone-500 shrink-0" />
          <select
            v-model="sortBy"
            class="px-3.5 py-2.5 rounded-xl bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-800 text-sm font-medium focus:outline-none focus:ring-2 focus:ring-brand-500"
          >
            <option value="default">{{ ui.t('sortDefault') }}</option>
            <option value="popular">{{ ui.t('sortPopular') }}</option>
            <option value="price_asc">{{ ui.t('sortPriceAsc') }}</option>
            <option value="price_desc">{{ ui.t('sortPriceDesc') }}</option>
          </select>
        </div>
      </div>

      <!-- Category Pills -->
      <div class="flex gap-2 overflow-x-auto no-scrollbar pb-3 mb-6">
        <button
          v-for="cat in categories"
          :key="cat"
          @click="selectedCategory = cat"
          class="shrink-0 px-4 py-2 rounded-full text-sm font-semibold border transition"
          :class="
            selectedCategory === cat
              ? 'bg-brand-600 text-white border-brand-600 shadow-sm'
              : 'bg-white dark:bg-stone-900 text-stone-700 dark:text-stone-300 border-cream-300 dark:border-stone-800 hover:border-brand-400'
          "
        >
          {{ getCatLabel(cat) }}
        </button>
      </div>

      <!-- Loading Skeleton -->
      <div v-if="loading" class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-4 sm:gap-5">
        <div
          v-for="n in 8"
          :key="n"
          class="rounded-2xl bg-white dark:bg-stone-900 border border-cream-200 dark:border-stone-800 p-3 animate-pulse"
        >
          <div class="aspect-square rounded-xl bg-cream-200 dark:bg-stone-800"></div>
          <div class="h-4 bg-cream-200 dark:bg-stone-800 rounded mt-3 w-3/4"></div>
          <div class="h-3 bg-cream-200 dark:bg-stone-800 rounded mt-2 w-1/2"></div>
        </div>
      </div>

      <!-- Empty state -->
      <div
        v-else-if="filteredProducts.length === 0"
        class="text-center py-16 bg-white dark:bg-stone-900 rounded-3xl border border-cream-200 dark:border-stone-800"
      >
        <div class="text-4xl mb-2">🔍</div>
        <p class="font-semibold">{{ ui.lang === 'vi' ? 'Không tìm thấy sản phẩm phù hợp' : '找不到符合條件的商品' }}</p>
      </div>

      <!-- Products Grid -->
      <div v-else class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3.5 sm:gap-5">
        <ProductCard
          v-for="prod in filteredProducts"
          :key="prod.id"
          :product="prod"
          @select="selectedProduct = $event"
        />
      </div>
    </section>

    <!-- Mobile Sticky Cart Bar -->
    <div
      v-if="cart.totalCount > 0"
      class="sm:hidden fixed bottom-3 left-3 right-3 z-30 bg-stone-900/95 dark:bg-white/95 text-white dark:text-stone-900 rounded-2xl px-4 py-3 shadow-2xl flex items-center justify-between backdrop-blur-md"
    >
      <div>
        <div class="text-xs opacity-75">{{ cart.totalCount }} {{ ui.lang === 'vi' ? 'sản phẩm' : '件商品' }}</div>
        <div class="font-extrabold text-base">NT${{ cart.subtotal.toLocaleString() }}</div>
      </div>
      <RouterLink
        to="/checkout"
        class="px-5 py-2.5 rounded-xl bg-brand-600 text-white font-bold text-sm"
      >
        {{ ui.t('checkout') }} →
      </RouterLink>
    </div>

    <ProductModal :product="selectedProduct" @close="selectedProduct = null" />
  </div>
</template>
