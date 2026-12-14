<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import Navbar from '@/components/Navbar.vue'
import MobileBottomNav from '@/components/MobileBottomNav.vue'
import CartDrawer from '@/components/CartDrawer.vue'
import ToastContainer from '@/components/ToastContainer.vue'
import BrandLogo from '@/components/BrandLogo.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()

const isAdminRoute = computed(() => route.path.startsWith('/admin'))
const isNavigating = ref(false)

router.beforeEach(() => {
  isNavigating.value = true
})
router.afterEach(() => {
  setTimeout(() => {
    isNavigating.value = false
  }, 160)
})

onMounted(() => {
  auth.initSession()
})
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <!-- Subtle top loading bar -->
    <div
      class="fixed top-0 left-0 right-0 h-0.5 z-[70] pointer-events-none transition-opacity duration-200"
      :class="isNavigating ? 'opacity-100' : 'opacity-0'"
    >
      <div class="h-full bg-gradient-to-r from-brand-500 via-gold-400 to-brand-600 animate-pulse"></div>
    </div>

    <Navbar v-if="!isAdminRoute" />

    <main class="flex-1">
      <RouterView v-slot="{ Component }">
        <Transition name="page-fade" mode="out-in">
          <component :is="Component" />
        </Transition>
      </RouterView>
    </main>

    <footer
      v-if="!isAdminRoute"
      class="border-t border-cream-300/80 dark:border-stone-800 bg-white/80 dark:bg-stone-900/80 py-8 mt-14 pb-24 md:pb-8"
    >
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 flex flex-col sm:flex-row items-center justify-between gap-4 text-sm text-stone-500 dark:text-stone-400">
        <div class="flex items-center gap-2.5 font-semibold text-stone-800 dark:text-stone-200">
          <BrandLogo size="w-7 h-7 rounded-lg" />
          <span>{{ ui.t('brandName') }}</span>
        </div>
        <div class="flex flex-wrap items-center justify-center gap-5 text-xs sm:text-sm">
          <RouterLink to="/" class="hover:text-brand-600 transition">{{ ui.t('navShop') }}</RouterLink>
          <RouterLink to="/track" class="hover:text-brand-600 transition">{{ ui.t('trackOrder') }}</RouterLink>
          <RouterLink to="/checkout" class="hover:text-brand-600 transition">{{ ui.t('checkout') }}</RouterLink>
          <span class="text-stone-400">© {{ new Date().getFullYear() }} Alan Shop</span>
        </div>
      </div>
    </footer>

    <MobileBottomNav v-if="!isAdminRoute" />
    <CartDrawer />
    <ToastContainer />
  </div>
</template>
