<script setup>
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import Navbar from '@/components/Navbar.vue'
import CartDrawer from '@/components/CartDrawer.vue'
import ToastContainer from '@/components/ToastContainer.vue'

const route = useRoute()
const auth = useAuthStore()

const isAdminRoute = computed(() => route.path.startsWith('/admin'))

onMounted(() => {
  if (auth.token) {
    auth.fetchMe()
  }
})
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <Navbar v-if="!isAdminRoute" />
    <main class="flex-1">
      <RouterView />
    </main>
    <footer
      v-if="!isAdminRoute"
      class="border-t border-cream-300 dark:border-stone-800 bg-white/80 dark:bg-stone-900/80 py-8 mt-14"
    >
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 flex flex-col sm:flex-row items-center justify-between gap-4 text-sm text-stone-500 dark:text-stone-400">
        <div class="flex items-center gap-2 font-semibold text-stone-800 dark:text-stone-200">
          <span class="text-lg">🇻🇳</span>
          <span>Alan Shop — 艾倫專業越南代購</span>
        </div>
        <div class="flex flex-wrap items-center justify-center gap-4">
          <RouterLink to="/" class="hover:text-brand-600 transition">Shop</RouterLink>
          <RouterLink to="/track" class="hover:text-brand-600 transition">Tra cứu đơn / 訂單查詢</RouterLink>
          <RouterLink to="/checkout" class="hover:text-brand-600 transition">Checkout</RouterLink>
          <span>Vue 3 + Go + Neon + Vercel</span>
        </div>
      </div>
    </footer>

    <CartDrawer />
    <ToastContainer />
  </div>
</template>
