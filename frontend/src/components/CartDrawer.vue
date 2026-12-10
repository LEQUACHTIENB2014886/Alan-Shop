<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { X, Plus, Minus, Trash2, ShoppingBag, Truck, ArrowRight } from 'lucide-vue-next'
import { useUiStore } from '@/stores/ui'
import { useCartStore } from '@/stores/cart'

const router = useRouter()
const ui = useUiStore()
const cart = useCartStore()

const freeShipThreshold = 1500
const freeShipRemaining = computed(() => Math.max(0, freeShipThreshold - cart.subtotal))
const freeShipProgress = computed(() => Math.min(100, Math.round((cart.subtotal / freeShipThreshold) * 100)))

function goCheckout() {
  ui.cartOpen = false
  router.push('/checkout')
}
</script>

<template>
  <Transition name="fade">
    <div
      v-if="ui.cartOpen"
      @click="ui.cartOpen = false"
      class="fixed inset-0 bg-black/50 backdrop-blur-xs z-50"
    ></div>
  </Transition>

  <Transition name="slide-right">
    <aside
      v-if="ui.cartOpen"
      class="fixed top-0 right-0 bottom-0 w-full max-w-md bg-white dark:bg-stone-900 shadow-2xl z-50 flex flex-col"
    >
      <!-- Header -->
      <div class="px-5 py-4 border-b border-cream-200 dark:border-stone-800 flex items-center justify-between">
        <div class="flex items-center gap-2.5">
          <ShoppingBag class="w-5 h-5 text-brand-600" />
          <h2 class="font-bold text-lg">{{ ui.t('cartTitle') }}</h2>
          <span class="px-2 py-0.5 rounded-full bg-brand-100 dark:bg-brand-900/40 text-brand-700 dark:text-brand-300 text-xs font-bold">
            {{ cart.totalCount }}
          </span>
        </div>
        <button
          @click="ui.cartOpen = false"
          class="p-2 rounded-lg hover:bg-cream-100 dark:hover:bg-stone-800 transition"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Free shipping progress -->
      <div v-if="cart.items.length > 0" class="px-5 py-3 bg-cream-50 dark:bg-stone-950/60 border-b border-cream-200 dark:border-stone-800">
        <div class="flex items-center gap-2 text-xs font-medium mb-1.5">
          <Truck class="w-4 h-4 text-brand-600 shrink-0" />
          <span v-if="freeShipRemaining > 0">
            {{ ui.lang === 'vi'
              ? `Mua thêm NT$${freeShipRemaining.toLocaleString()} để được miễn phí vận chuyển!`
              : `再買 NT$${freeShipRemaining.toLocaleString()} 即享全館免運費！` }}
          </span>
          <span v-else class="text-emerald-600 dark:text-emerald-400 font-semibold">
            {{ ui.lang === 'vi' ? '🎉 Bạn đã đạt điều kiện Miễn phí vận chuyển!' : '🎉 已達免運門檻！' }}
          </span>
        </div>
        <div class="w-full h-1.5 rounded-full bg-cream-300 dark:bg-stone-800 overflow-hidden">
          <div
            class="h-full bg-gradient-to-r from-brand-500 to-gold-500 transition-all duration-300"
            :style="{ width: freeShipProgress + '%' }"
          ></div>
        </div>
      </div>

      <!-- Cart Items -->
      <div class="flex-1 overflow-y-auto p-5 space-y-3">
        <div v-if="cart.items.length === 0" class="h-full flex flex-col items-center justify-center text-center py-12">
          <div class="w-16 h-16 rounded-2xl bg-cream-100 dark:bg-stone-800 flex items-center justify-center text-3xl mb-3">
            🛒
          </div>
          <p class="font-semibold text-stone-800 dark:text-stone-200">{{ ui.t('cartEmpty') }}</p>
          <p class="text-sm text-stone-500 mt-1">{{ ui.t('cartEmptySub') }}</p>
        </div>

        <div
          v-for="item in cart.items"
          :key="item.id"
          class="flex gap-3 p-3 rounded-2xl border border-cream-200 dark:border-stone-800 bg-cream-50/60 dark:bg-stone-950/40"
        >
          <div class="w-16 h-16 rounded-xl overflow-hidden bg-cream-200 dark:bg-stone-800 shrink-0 flex items-center justify-center">
            <img v-if="item.image_url" :src="item.image_url" :alt="item.name" class="w-full h-full object-cover" />
            <span v-else class="text-2xl">{{ item.emoji || '🛍️' }}</span>
          </div>
          <div class="flex-1 min-w-0">
            <div class="flex items-start justify-between gap-2">
              <h3 class="font-semibold text-sm truncate">{{ item.name }}</h3>
              <button @click="cart.removeItem(item.id)" class="text-stone-400 hover:text-red-500 transition">
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
            <p v-if="item.spec" class="text-xs text-stone-500 truncate">{{ item.spec }}</p>
            <div class="mt-2 flex items-center justify-between">
              <span class="font-bold text-sm text-brand-600 dark:text-brand-400">
                NT${{ (item.price * item.quantity).toLocaleString() }}
              </span>
              <div class="flex items-center gap-1.5 bg-white dark:bg-stone-800 border border-cream-300 dark:border-stone-700 rounded-lg p-0.5">
                <button
                  @click="cart.updateQty(item.id, item.quantity - 1)"
                  class="w-6 h-6 flex items-center justify-center rounded-md hover:bg-cream-100 dark:hover:bg-stone-700"
                >
                  <Minus class="w-3.5 h-3.5" />
                </button>
                <span class="w-6 text-center text-xs font-bold">{{ item.quantity }}</span>
                <button
                  @click="cart.updateQty(item.id, item.quantity + 1)"
                  class="w-6 h-6 flex items-center justify-center rounded-md hover:bg-cream-100 dark:hover:bg-stone-700"
                >
                  <Plus class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div v-if="cart.items.length > 0" class="p-5 border-t border-cream-200 dark:border-stone-800 space-y-3 bg-white dark:bg-stone-900">
        <div class="flex items-center justify-between text-base">
          <span class="text-stone-600 dark:text-stone-400 font-medium">{{ ui.t('subtotal') }}</span>
          <span class="text-xl font-bold text-brand-600 dark:text-brand-400">NT${{ cart.subtotal.toLocaleString() }}</span>
        </div>
        <button
          @click="goCheckout"
          class="w-full py-3.5 px-5 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-semibold flex items-center justify-center gap-2 shadow-lg shadow-brand-600/20 transition"
        >
          <span>{{ ui.t('checkout') }}</span>
          <ArrowRight class="w-4 h-4" />
        </button>
      </div>
    </aside>
  </Transition>
</template>
