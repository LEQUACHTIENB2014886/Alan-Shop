<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  LayoutDashboard,
  Tags,
  Package,
  ShoppingCart,
  Users,
  Store,
  LogOut,
  Menu,
  X,
  Sun,
  Moon,
  Languages,
} from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import BrandLogo from '@/components/BrandLogo.vue'

const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()
const sidebarOpen = ref(false)

function logout() {
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <div class="min-h-screen flex bg-cream-100 dark:bg-stone-950">
    <!-- Mobile backdrop -->
    <div
      v-if="sidebarOpen"
      @click="sidebarOpen = false"
      class="fixed inset-0 bg-black/50 z-40 lg:hidden"
    ></div>

    <!-- Sidebar -->
    <aside
      class="fixed lg:static inset-y-0 left-0 z-50 w-64 bg-stone-950 text-stone-100 flex flex-col transition-transform duration-200 lg:translate-x-0"
      :class="sidebarOpen ? 'translate-x-0' : '-translate-x-full'"
    >
      <div class="h-16 px-5 flex items-center justify-between border-b border-stone-800">
        <div class="flex items-center gap-2.5">
          <BrandLogo size="w-9 h-9" />
          <div>
            <div class="font-extrabold text-sm tracking-tight">Alan Shop Admin</div>
            <div class="text-[10px] uppercase tracking-widest text-gold-400 font-bold">
              {{ auth.user?.role }} portal
            </div>
          </div>
        </div>
        <button @click="sidebarOpen = false" class="lg:hidden p-1 text-stone-400">
          <X class="w-5 h-5" />
        </button>
      </div>

      <nav class="flex-1 p-3 space-y-1">
        <RouterLink
          to="/admin"
          exact-active-class="bg-brand-600 text-white"
          @click="sidebarOpen = false"
          class="flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium text-stone-300 hover:bg-stone-800 hover:text-white transition"
        >
          <LayoutDashboard class="w-4 h-4" />
          {{ ui.t('adminOverview') }}
        </RouterLink>
        <RouterLink
          to="/admin/orders"
          active-class="bg-brand-600 text-white"
          @click="sidebarOpen = false"
          class="flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium text-stone-300 hover:bg-stone-800 hover:text-white transition"
        >
          <ShoppingCart class="w-4 h-4" />
          {{ ui.t('adminOrders') }}
        </RouterLink>
        <RouterLink
          to="/admin/categories"
          active-class="bg-brand-600 text-white"
          @click="sidebarOpen = false"
          class="flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium text-stone-300 hover:bg-stone-800 hover:text-white transition"
        >
          <Tags class="w-4 h-4" />
          {{ ui.lang === 'vi' ? 'Phân loại sản phẩm' : ui.lang === 'en' ? 'Categories' : '商品分類' }}
        </RouterLink>
        <RouterLink
          to="/admin/products"
          active-class="bg-brand-600 text-white"
          @click="sidebarOpen = false"
          class="flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium text-stone-300 hover:bg-stone-800 hover:text-white transition"
        >
          <Package class="w-4 h-4" />
          {{ ui.t('adminProducts') }}
        </RouterLink>
        <RouterLink
          v-if="auth.isAdmin"
          to="/admin/users"
          active-class="bg-brand-600 text-white"
          @click="sidebarOpen = false"
          class="flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium text-stone-300 hover:bg-stone-800 hover:text-white transition"
        >
          <Users class="w-4 h-4" />
          {{ ui.t('adminUsers') }}
        </RouterLink>
      </nav>

      <div class="p-3 border-t border-stone-800 space-y-1">
        <RouterLink
          to="/"
          class="flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium text-stone-300 hover:bg-stone-800 transition"
        >
          <Store class="w-4 h-4" />
          {{ ui.t('backToStore') }}
        </RouterLink>
        <button
          @click="logout"
          class="w-full flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium text-red-400 hover:bg-red-950/50 transition"
        >
          <LogOut class="w-4 h-4" />
          {{ ui.t('logout') }}
        </button>
      </div>
    </aside>

    <!-- Main Content -->
    <div class="flex-1 flex flex-col min-w-0">
      <header class="h-14 sm:h-16 bg-white dark:bg-stone-900 border-b border-cream-300 dark:border-stone-800 px-3.5 sm:px-6 flex items-center justify-between gap-2 sticky top-0 z-30">
        <div class="flex items-center gap-2.5 min-w-0">
          <button
            @click="sidebarOpen = true"
            class="lg:hidden p-2 rounded-xl border border-cream-300 dark:border-stone-700 shrink-0"
          >
            <Menu class="w-5 h-5" />
          </button>
          <h1 class="font-bold text-sm sm:text-lg truncate">
            {{ ui.t('adminSystemTitle') }}
          </h1>
        </div>

        <div class="flex items-center gap-2">
          <div class="flex items-center rounded-lg border border-cream-300 dark:border-stone-700 p-0.5 bg-cream-50 dark:bg-stone-950">
            <button
              v-for="opt in [
                { code: 'vi', label: 'VI' },
                { code: 'en', label: 'EN' },
                { code: 'zh', label: '繁中' },
              ]"
              :key="opt.code"
              @click="ui.setLang(opt.code)"
              class="px-2 py-1 rounded-md text-[11px] font-bold transition"
              :class="ui.lang === opt.code ? 'bg-brand-600 text-white' : 'text-stone-600 dark:text-stone-400'"
            >
              {{ opt.label }}
            </button>
          </div>
          <button @click="ui.toggleTheme" class="p-2 rounded-lg border border-cream-300 dark:border-stone-700">
            <Sun v-if="ui.dark" class="w-4 h-4 text-gold-400" />
            <Moon v-else class="w-4 h-4 text-stone-600" />
          </button>
          <div class="hidden sm:flex items-center gap-2 pl-2 border-l border-cream-200 dark:border-stone-800">
            <div class="text-right leading-tight">
              <div class="text-xs font-bold">{{ auth.user?.full_name }}</div>
              <div class="text-[10px] uppercase text-brand-600 font-bold">{{ auth.user?.role }}</div>
            </div>
          </div>
        </div>
      </header>

      <div class="flex-1 p-4 sm:p-6 lg:p-8 max-w-7xl w-full mx-auto">
        <RouterView v-slot="{ Component }">
          <Transition name="page-fade" mode="out-in">
            <component :is="Component" />
          </Transition>
        </RouterView>
      </div>
    </div>
  </div>
</template>
