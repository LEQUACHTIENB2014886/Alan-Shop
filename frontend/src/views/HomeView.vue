<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { Search, SlidersHorizontal, Sparkles, ShieldCheck, Truck, CreditCard, Loader2 } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useUiStore } from '@/stores/ui'
import { useCartStore } from '@/stores/cart'
import ProductCard from '@/components/ProductCard.vue'
import ProductModal from '@/components/ProductModal.vue'

const ui = useUiStore()
const cart = useCartStore()

const PAGE_SIZE = 12
const categories = ref([])
const products = ref([])
const totalProducts = ref(0)
const page = ref(1)
const hasMore = ref(false)
const loading = ref(true)
const loadingMore = ref(false)

const selectedCategory = ref('all')
const searchQuery = ref('')
const sortBy = ref('default')
const selectedProduct = ref(null)

const loadMoreSentinel = ref(null)
let observer = null
let searchDebounce = null

function getCatLabel(cat) {
  if (ui.lang === 'en') return cat.name_en || cat.name_vi
  if (ui.lang === 'zh') return cat.name_zh || cat.name_vi
  return cat.name_vi
}

async function loadCategories() {
  try {
    const res = await api.getCategories()
    categories.value = res.categories || []
  } catch {}
}

async function fetchProducts(reset = true) {
  if (reset) {
    loading.value = true
    page.value = 1
  } else {
    if (loadingMore.value || !hasMore.value) return
    loadingMore.value = true
    page.value += 1
  }

  try {
    const res = await api.getProducts({
      category: selectedCategory.value === 'all' ? '' : selectedCategory.value,
      search: searchQuery.value.trim(),
      sort: sortBy.value === 'default' ? '' : sortBy.value,
      page: page.value,
      limit: PAGE_SIZE,
    })
    const batch = res.products || []
    products.value = reset ? batch : [...products.value, ...batch]
    totalProducts.value = res.total || 0
    hasMore.value = !!res.has_more
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    loading.value = false
    loadingMore.value = false
  }
}

function selectCategory(slug) {
  if (selectedCategory.value === slug) return
  selectedCategory.value = slug
  fetchProducts(true)
}

watch(sortBy, () => fetchProducts(true))
watch(searchQuery, () => {
  clearTimeout(searchDebounce)
  searchDebounce = setTimeout(() => fetchProducts(true), 280)
})

function setupObserver() {
  if (observer) observer.disconnect()
  observer = new IntersectionObserver(
    (entries) => {
      if (entries[0]?.isIntersecting && hasMore.value && !loading.value && !loadingMore.value) {
        fetchProducts(false)
      }
    },
    { rootMargin: '220px' }
  )
  if (loadMoreSentinel.value) {
    observer.observe(loadMoreSentinel.value)
  }
}

watch(loadMoreSentinel, (el) => {
  if (el) setupObserver()
})

onMounted(async () => {
  await Promise.all([loadCategories(), fetchProducts(true)])
  setupObserver()
})

onUnmounted(() => {
  clearTimeout(searchDebounce)
  if (observer) observer.disconnect()
})
</script>

<template>
  <div>
    <!-- Hero Section -->
    <section class="relative overflow-hidden bg-gradient-to-br from-brand-700 via-brand-600 to-amber-700 text-white">
      <div class="absolute inset-0 opacity-15 pointer-events-none" style="background-image: radial-gradient(#fff 1px, transparent 1px); background-size: 24px 24px;"></div>
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-7 sm:py-14 lg:py-18 relative">
        <div class="max-w-2xl">
          <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-white/15 backdrop-blur-xs text-[11px] sm:text-sm font-semibold mb-3 border border-white/20">
            <Sparkles class="w-3.5 h-3.5 text-gold-400" />
            {{ ui.t('heroBadge') }}
          </span>
          <h1 class="text-2xl sm:text-4xl lg:text-5xl font-extrabold tracking-tight leading-snug sm:leading-tight">
            {{ ui.t('heroTitle') }}
          </h1>
          <p class="mt-2.5 sm:mt-4 text-xs sm:text-base text-white/90 leading-relaxed max-w-xl line-clamp-3 sm:line-clamp-none">
            {{ ui.t('heroDesc') }}
          </p>
          <div class="mt-5 sm:mt-7 flex flex-wrap gap-2.5 sm:gap-3">
            <a
              href="#catalog"
              class="px-5 sm:px-6 py-2.5 sm:py-3 rounded-xl bg-white text-brand-700 font-bold text-xs sm:text-base shadow-lg hover:bg-cream-100 active:scale-95 transition"
            >
              {{ ui.t('shopNow') }}
            </a>
            <RouterLink
              to="/track"
              class="px-4 sm:px-5 py-2.5 sm:py-3 rounded-xl bg-white/15 hover:bg-white/25 text-white font-semibold text-xs sm:text-base border border-white/25 active:scale-95 transition"
            >
              {{ ui.t('trackOrder') }}
            </RouterLink>
          </div>
        </div>

        <!-- Trust Highlights: horizontal scroll on mobile, 3-col grid on tablet/desktop -->
        <div class="mt-6 sm:mt-10 flex sm:grid sm:grid-cols-3 gap-2.5 sm:gap-3 overflow-x-auto no-scrollbar max-w-3xl pb-1">
          <div class="shrink-0 w-[210px] sm:w-auto flex items-center gap-2.5 px-3.5 py-2.5 sm:py-3 rounded-2xl bg-white/10 backdrop-blur-xs border border-white/15">
            <Truck class="w-4 h-4 sm:w-5 sm:h-5 text-gold-400 shrink-0" />
            <div class="text-xs sm:text-sm">
              <div class="font-bold">{{ ui.t('trustShippingTitle') }}</div>
              <div class="text-white/75 text-[11px] sm:text-xs">{{ ui.t('trustShippingSub') }}</div>
            </div>
          </div>
          <div class="shrink-0 w-[210px] sm:w-auto flex items-center gap-2.5 px-3.5 py-2.5 sm:py-3 rounded-2xl bg-white/10 backdrop-blur-xs border border-white/15">
            <CreditCard class="w-4 h-4 sm:w-5 sm:h-5 text-gold-400 shrink-0" />
            <div class="text-xs sm:text-sm">
              <div class="font-bold">{{ ui.t('trustPaymentTitle') }}</div>
              <div class="text-white/75 text-[11px] sm:text-xs">{{ ui.t('trustPaymentSub') }}</div>
            </div>
          </div>
          <div class="shrink-0 w-[210px] sm:w-auto flex items-center gap-2.5 px-3.5 py-2.5 sm:py-3 rounded-2xl bg-white/10 backdrop-blur-xs border border-white/15">
            <ShieldCheck class="w-4 h-4 sm:w-5 sm:h-5 text-gold-400 shrink-0" />
            <div class="text-xs sm:text-sm">
              <div class="font-bold">{{ ui.t('trustAuthTitle') }}</div>
              <div class="text-white/75 text-[11px] sm:text-xs">{{ ui.t('trustAuthSub') }}</div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Catalog Section -->
    <section id="catalog" class="max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 py-5 sm:py-10">
      <!-- Sticky Search + Categories Bar on Mobile -->
      <div class="sticky top-14 sm:static z-30 -mx-3 px-3 sm:mx-0 sm:px-0 pt-2 pb-2 sm:py-0 bg-cream-100/95 dark:bg-stone-950/95 sm:bg-transparent backdrop-blur-md sm:backdrop-blur-none mb-4 sm:mb-6 space-y-2.5 sm:space-y-4">
        <!-- Search + Sort Toolbar -->
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 sm:gap-3">
          <div class="relative flex-1 max-w-xl">
            <Search class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="ui.t('searchPlaceholder')"
              class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-800 text-base sm:text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 transition"
            />
          </div>

          <div class="flex items-center justify-between sm:justify-end gap-2">
            <span v-if="!loading" class="text-xs text-stone-500 font-medium">
              {{ products.length }} / {{ totalProducts }} {{ ui.t('itemsUnit') }}
            </span>
            <div class="flex items-center gap-1.5">
              <SlidersHorizontal class="w-3.5 h-3.5 text-stone-500 shrink-0" />
              <select
                v-model="sortBy"
                class="px-3 py-2 rounded-xl bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-800 text-xs sm:text-sm font-medium focus:outline-none focus:ring-2 focus:ring-brand-500"
              >
                <option value="default">{{ ui.t('sortDefault') }}</option>
                <option value="popular">{{ ui.t('sortPopular') }}</option>
                <option value="price_asc">{{ ui.t('sortPriceAsc') }}</option>
                <option value="price_desc">{{ ui.t('sortPriceDesc') }}</option>
              </select>
            </div>
          </div>
        </div>

        <!-- Dynamic Category Pills (from Neon DB) -->
        <div class="flex gap-1.5 sm:gap-2 overflow-x-auto no-scrollbar pb-1">
          <button
            @click="selectCategory('all')"
            class="shrink-0 px-3.5 sm:px-4 py-1.5 sm:py-2 rounded-full text-xs sm:text-sm font-semibold border transition-all active:scale-95"
            :class="
              selectedCategory === 'all'
                ? 'bg-brand-600 text-white border-brand-600 shadow-sm'
                : 'bg-white dark:bg-stone-900 text-stone-700 dark:text-stone-300 border-cream-300 dark:border-stone-800 hover:border-brand-400'
            "
          >
            {{ ui.t('allCategories') }}
          </button>

          <button
            v-for="cat in categories"
            :key="cat.id"
            @click="selectCategory(cat.slug)"
            class="shrink-0 px-3.5 sm:px-4 py-1.5 sm:py-2 rounded-full text-xs sm:text-sm font-semibold border transition-all active:scale-95 flex items-center gap-1.5"
            :class="
              selectedCategory === cat.slug
                ? 'bg-brand-600 text-white border-brand-600 shadow-sm'
                : 'bg-white dark:bg-stone-900 text-stone-700 dark:text-stone-300 border-cream-300 dark:border-stone-800 hover:border-brand-400'
            "
          >
            <span>{{ cat.emoji }}</span>
            <span>{{ getCatLabel(cat) }}</span>
            <span
              class="text-[10px] sm:text-[11px] px-1.5 py-0.2 rounded-full"
              :class="selectedCategory === cat.slug ? 'bg-white/20 text-white' : 'bg-cream-100 dark:bg-stone-800 text-stone-500'"
            >
              {{ cat.product_count }}
            </span>
          </button>
        </div>
      </div>

      <!-- Initial Shimmer Skeleton -->
      <div v-if="loading" class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3.5 sm:gap-5">
        <div
          v-for="n in 8"
          :key="n"
          class="rounded-2xl bg-white dark:bg-stone-900 border border-cream-200 dark:border-stone-800 p-3.5 space-y-3"
        >
          <div class="aspect-square rounded-xl shimmer"></div>
          <div class="h-4 rounded-lg shimmer w-4/5"></div>
          <div class="h-3 rounded-lg shimmer w-1/2"></div>
          <div class="flex justify-between items-center pt-2">
            <div class="h-5 rounded-lg shimmer w-20"></div>
            <div class="w-9 h-9 rounded-xl shimmer"></div>
          </div>
        </div>
      </div>

      <!-- Empty state -->
      <div
        v-else-if="products.length === 0"
        class="text-center py-16 bg-white dark:bg-stone-900 rounded-3xl border border-cream-200 dark:border-stone-800"
      >
        <div class="text-4xl mb-2">🔍</div>
        <p class="font-semibold">{{ ui.t('noProductsFound') }}</p>
      </div>

      <!-- Products Grid + Lazy-Load Infinite Scroll -->
      <div v-else>
        <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3.5 sm:gap-5">
          <ProductCard
            v-for="prod in products"
            :key="prod.id"
            :product="prod"
            @select="selectedProduct = $event"
          />
        </div>

        <!-- Loading More Shimmer Row -->
        <div v-if="loadingMore" class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3.5 sm:gap-5 mt-5">
          <div
            v-for="n in 4"
            :key="n"
            class="rounded-2xl bg-white dark:bg-stone-900 border border-cream-200 dark:border-stone-800 p-3.5 space-y-3"
          >
            <div class="aspect-square rounded-xl shimmer"></div>
            <div class="h-4 rounded-lg shimmer w-3/4"></div>
            <div class="h-3 rounded-lg shimmer w-1/2"></div>
          </div>
        </div>

        <!-- Infinite Scroll Sentinel + Manual Fallback Button -->
        <div ref="loadMoreSentinel" class="mt-8 flex flex-col items-center justify-center gap-3">
          <button
            v-if="hasMore"
            @click="fetchProducts(false)"
            :disabled="loadingMore"
            class="px-6 py-2.5 rounded-full bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-700 hover:border-brand-500 text-sm font-semibold flex items-center gap-2 shadow-xs transition"
          >
            <Loader2 v-if="loadingMore" class="w-4 h-4 animate-spin text-brand-600" />
            <span>
              {{
                ui.lang === 'vi'
                  ? `Tải thêm sản phẩm (${products.length}/${totalProducts})`
                  : ui.lang === 'en'
                  ? `Load more (${products.length}/${totalProducts})`
                  : `載入更多商品 (${products.length}/${totalProducts})`
              }}
            </span>
          </button>
          <p v-else-if="totalProducts > PAGE_SIZE" class="text-xs text-stone-400">
            {{
              ui.lang === 'vi'
                ? `Đã hiển thị tất cả ${totalProducts} sản phẩm`
                : ui.lang === 'en'
                ? `Showing all ${totalProducts} products`
                : `已顯示全部 ${totalProducts} 件商品`
            }}
          </p>
        </div>
      </div>
    </section>

    <ProductModal :product="selectedProduct" @close="selectedProduct = null" />
  </div>
</template>
