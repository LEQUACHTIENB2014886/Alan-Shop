<script setup>
import { ref, watch } from 'vue'
import { X, Plus, Minus, ShoppingCart, CheckCircle2 } from 'lucide-vue-next'
import { useCartStore } from '@/stores/cart'
import { useUiStore } from '@/stores/ui'

const props = defineProps({
  product: { type: Object, default: null },
})
const emit = defineEmits(['close'])

const cart = useCartStore()
const ui = useUiStore()
const qty = ref(1)

watch(
  () => props.product,
  () => {
    qty.value = 1
  }
)

function addAndClose() {
  if (!props.product || props.product.price <= 0) return
  cart.addItem(props.product, qty.value)
  ui.notify(`${props.product.name} × ${qty.value}`)
  emit('close')
}
</script>

<template>
  <Transition name="fade">
    <div
      v-if="product"
      @click.self="emit('close')"
      class="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4"
    >
      <div class="bg-white dark:bg-stone-900 rounded-3xl max-w-2xl w-full overflow-hidden shadow-2xl border border-cream-300 dark:border-stone-800 grid sm:grid-cols-2">
        <div class="relative aspect-square bg-cream-100 dark:bg-stone-800 flex items-center justify-center">
          <img v-if="product.image_url" :src="product.image_url" :alt="product.name" class="w-full h-full object-cover" />
          <span v-else class="text-7xl">{{ product.emoji || '🛍️' }}</span>
          <button
            @click="emit('close')"
            class="sm:hidden absolute top-3 right-3 p-2 rounded-full bg-black/50 text-white"
          >
            <X class="w-4 h-4" />
          </button>
        </div>

        <div class="p-6 flex flex-col">
          <div class="flex items-start justify-between gap-2">
            <span class="px-2.5 py-1 rounded-lg bg-brand-50 dark:bg-brand-900/30 text-brand-700 dark:text-brand-300 text-xs font-semibold">
              {{ product.category }}
            </span>
            <button
              @click="emit('close')"
              class="hidden sm:flex p-1.5 rounded-lg hover:bg-cream-100 dark:hover:bg-stone-800"
            >
              <X class="w-5 h-5" />
            </button>
          </div>

          <h2 class="text-xl font-bold mt-3">{{ product.name }}</h2>
          <p v-if="product.spec" class="text-sm text-stone-500 dark:text-stone-400 mt-1">{{ product.spec }}</p>

          <div class="mt-4">
            <span v-if="product.price > 0" class="text-2xl font-extrabold text-brand-600 dark:text-brand-400">
              NT${{ product.price.toLocaleString() }}
            </span>
            <span v-else class="text-lg font-bold text-amber-600">{{ ui.t('inquirePrice') }}</span>
          </div>

          <p class="text-sm text-stone-600 dark:text-stone-300 mt-4 leading-relaxed">
            {{ product.description }}
          </p>

          <div class="mt-4 flex items-center gap-2 text-xs text-emerald-600 dark:text-emerald-400">
            <CheckCircle2 class="w-4 h-4" />
            <span>
              {{ ui.lang === 'vi'
                ? `Còn ${product.stock} sản phẩm • Đã bán ${product.sold_count}`
                : `庫存 ${product.stock} 件 • 已售出 ${product.sold_count}` }}
            </span>
          </div>

          <div v-if="product.price > 0" class="mt-auto pt-6 space-y-3">
            <div class="flex items-center gap-3">
              <div class="flex items-center border border-cream-300 dark:border-stone-700 rounded-xl p-1">
                <button @click="qty = Math.max(1, qty - 1)" class="w-8 h-8 flex items-center justify-center rounded-lg hover:bg-cream-100 dark:hover:bg-stone-800">
                  <Minus class="w-4 h-4" />
                </button>
                <span class="w-10 text-center font-bold">{{ qty }}</span>
                <button @click="qty++" class="w-8 h-8 flex items-center justify-center rounded-lg hover:bg-cream-100 dark:hover:bg-stone-800">
                  <Plus class="w-4 h-4" />
                </button>
              </div>

              <button
                @click="addAndClose"
                class="flex-1 py-3 px-4 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-semibold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
              >
                <ShoppingCart class="w-4 h-4" />
                <span>{{ ui.t('addToCart') }}</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Transition>
</template>
