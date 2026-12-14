<script setup>
import { ref, computed } from 'vue'
import { Plus, Minus, ShoppingCart, Flame } from 'lucide-vue-next'
import { useCartStore } from '@/stores/cart'
import { useUiStore } from '@/stores/ui'
import { categoryLabels } from '@/i18n/messages'

const props = defineProps({
  product: { type: Object, required: true },
})
const emit = defineEmits(['select'])

const cart = useCartStore()
const ui = useUiStore()
const imgLoaded = ref(false)

const qty = computed(() => cart.getQty(props.product.id))
const catName = computed(() => categoryLabels[props.product.category]?.[ui.lang] || props.product.category)

function handleAdd() {
  cart.addItem(props.product, 1)
  ui.notify(`${props.product.name} +1`)
}
</script>

<template>
  <article
    class="group bg-white dark:bg-stone-900 rounded-2xl border border-cream-300/70 dark:border-stone-800 overflow-hidden hover:shadow-xl hover:shadow-stone-900/5 dark:hover:shadow-black/30 hover:-translate-y-1 hover:border-brand-300/80 dark:hover:border-brand-700/60 transition-all duration-300 flex flex-col"
  >
    <!-- Image area with smooth shimmer fade-in -->
    <div
      @click="emit('select', product)"
      class="relative aspect-square bg-cream-100 dark:bg-stone-800 overflow-hidden cursor-pointer flex items-center justify-center"
    >
      <template v-if="product.image_url">
        <div v-if="!imgLoaded" class="absolute inset-0 shimmer"></div>
        <img
          :src="product.image_url"
          :alt="product.name"
          loading="lazy"
          @load="imgLoaded = true"
          class="w-full h-full object-cover group-hover:scale-105 transition-all duration-500"
          :class="imgLoaded ? 'opacity-100' : 'opacity-0'"
        />
      </template>
      <span v-else class="text-6xl group-hover:scale-110 transition-transform duration-300">
        {{ product.emoji || '🛍️' }}
      </span>

      <!-- Subtle badges -->
      <div class="absolute top-2.5 left-2.5 flex flex-wrap gap-1">
        <span
          v-if="product.sold_count >= 25"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-brand-600/95 backdrop-blur-xs text-white text-[11px] font-semibold shadow-sm"
        >
          <Flame class="w-3 h-3" /> {{ ui.t('bestseller') }}
        </span>
        <span
          v-else-if="product.is_featured"
          class="px-2 py-0.5 rounded-full bg-gold-400/95 text-stone-950 text-[11px] font-bold shadow-sm"
        >
          {{ ui.t('featured') }}
        </span>
      </div>

      <span class="absolute bottom-2.5 right-2.5 px-2 py-0.5 rounded-lg bg-black/50 backdrop-blur-xs text-white text-[10px] font-medium">
        {{ catName }}
      </span>
    </div>

    <!-- Body -->
    <div class="p-2.5 sm:p-4 flex flex-col flex-1">
      <h3
        @click="emit('select', product)"
        class="font-bold text-[13px] sm:text-base leading-snug text-stone-900 dark:text-stone-100 line-clamp-2 cursor-pointer group-hover:text-brand-600 transition-colors"
      >
        {{ product.name }}
      </h3>
      <p class="text-[11px] sm:text-xs text-stone-500 dark:text-stone-400 mt-1 line-clamp-1 min-h-[16px]">
        {{ product.spec || product.description }}
      </p>

      <div class="mt-auto pt-2.5 sm:pt-3 flex items-center justify-between gap-1.5">
        <div>
          <div v-if="product.price > 0" class="font-extrabold text-sm sm:text-lg text-brand-600 dark:text-brand-400">
            NT${{ product.price.toLocaleString() }}
          </div>
          <div v-else class="font-semibold text-[11px] sm:text-xs text-amber-600 dark:text-amber-400">
            {{ ui.t('inquirePrice') }}
          </div>
        </div>

        <template v-if="product.price > 0">
          <div
            v-if="qty > 0"
            class="flex items-center gap-1 bg-brand-50 dark:bg-brand-900/30 border border-brand-200 dark:border-brand-800 rounded-xl p-0.5"
          >
            <button
              @click="cart.updateQty(product.id, qty - 1)"
              class="w-7 h-7 rounded-lg flex items-center justify-center text-brand-700 dark:text-brand-300 hover:bg-brand-100 dark:hover:bg-brand-900/50 transition"
            >
              <Minus class="w-3.5 h-3.5" />
            </button>
            <span class="w-6 text-center text-xs font-bold text-brand-700 dark:text-brand-200">{{ qty }}</span>
            <button
              @click="cart.updateQty(product.id, qty + 1)"
              class="w-7 h-7 rounded-lg flex items-center justify-center text-brand-700 dark:text-brand-300 hover:bg-brand-100 dark:hover:bg-brand-900/50 transition"
            >
              <Plus class="w-3.5 h-3.5" />
            </button>
          </div>
          <button
            v-else
            @click="handleAdd"
            class="p-2.5 rounded-xl bg-brand-600 hover:bg-brand-700 active:scale-95 text-white shadow-sm hover:shadow transition-all flex items-center justify-center"
            :title="ui.t('addToCart')"
          >
            <ShoppingCart class="w-4 h-4" />
          </button>
        </template>
      </div>
    </div>
  </article>
</template>
