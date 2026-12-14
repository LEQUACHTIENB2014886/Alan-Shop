<script setup>
import { useRoute } from 'vue-router'
import { Store, ShoppingBag, PackageSearch, User } from 'lucide-vue-next'
import { useUiStore } from '@/stores/ui'
import { useCartStore } from '@/stores/cart'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const ui = useUiStore()
const cart = useCartStore()
const auth = useAuthStore()
</script>

<template>
  <nav
    class="md:hidden fixed bottom-0 left-0 right-0 z-40 bg-white/95 dark:bg-stone-950/95 backdrop-blur-md border-t border-cream-300/90 dark:border-stone-800 pb-[env(safe-area-inset-bottom)] shadow-[0_-4px_20px_rgba(0,0,0,0.06)]"
  >
    <div class="grid grid-cols-4 h-16">
      <RouterLink
        to="/"
        class="flex flex-col items-center justify-center gap-0.5 text-[11px] font-semibold transition"
        :class="route.path === '/' ? 'text-brand-600 dark:text-brand-400' : 'text-stone-500 dark:text-stone-400'"
      >
        <Store class="w-5 h-5" />
        <span class="truncate max-w-[72px]">{{ ui.t('navShop') }}</span>
      </RouterLink>

      <button
        type="button"
        @click="ui.cartOpen = true"
        class="relative flex flex-col items-center justify-center gap-0.5 text-[11px] font-semibold transition"
        :class="ui.cartOpen ? 'text-brand-600 dark:text-brand-400' : 'text-stone-500 dark:text-stone-400'"
      >
        <div class="relative">
          <ShoppingBag class="w-5 h-5" />
          <span
            v-if="cart.totalCount > 0"
            class="absolute -top-1.5 -right-2.5 min-w-[17px] h-[17px] px-1 rounded-full bg-brand-600 text-white text-[10px] font-extrabold flex items-center justify-center"
          >
            {{ cart.totalCount }}
          </span>
        </div>
        <span class="truncate max-w-[72px]">{{ ui.lang === 'vi' ? 'Giỏ hàng' : ui.lang === 'en' ? 'Cart' : '購物車' }}</span>
      </button>

      <RouterLink
        to="/track"
        class="flex flex-col items-center justify-center gap-0.5 text-[11px] font-semibold transition"
        :class="route.path === '/track' ? 'text-brand-600 dark:text-brand-400' : 'text-stone-500 dark:text-stone-400'"
      >
        <PackageSearch class="w-5 h-5" />
        <span class="truncate max-w-[72px]">{{ ui.t('trackOrder') }}</span>
      </RouterLink>

      <RouterLink
        :to="auth.isAuthenticated ? '/profile' : '/login'"
        class="flex flex-col items-center justify-center gap-0.5 text-[11px] font-semibold transition"
        :class="['/profile', '/login', '/register'].includes(route.path) ? 'text-brand-600 dark:text-brand-400' : 'text-stone-500 dark:text-stone-400'"
      >
        <User class="w-5 h-5" />
        <span class="truncate max-w-[72px]">
          {{ auth.isAuthenticated ? (ui.lang === 'vi' ? 'Tài khoản' : ui.lang === 'en' ? 'Account' : '會員') : ui.t('login') }}
        </span>
      </RouterLink>
    </div>
  </nav>
</template>
