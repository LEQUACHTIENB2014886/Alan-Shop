<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  ShoppingBag,
  User,
  LogOut,
  ShieldCheck,
  Sun,
  Moon,
  Languages,
  Menu,
  X,
  PackageSearch,
} from 'lucide-vue-next'
import { useUiStore } from '@/stores/ui'
import { useAuthStore } from '@/stores/auth'
import { useCartStore } from '@/stores/cart'

const router = useRouter()
const ui = useUiStore()
const auth = useAuthStore()
const cart = useCartStore()

const mobileOpen = ref(false)
const userMenuOpen = ref(false)

function handleLogout() {
  auth.logout()
  userMenuOpen.value = false
  mobileOpen.value = false
  ui.notify(ui.t('logoutSuccess'))
  router.push('/')
}
</script>

<template>
  <!-- Top announcement bar -->
  <div class="bg-brand-600 text-white text-xs sm:text-sm py-2 px-4 text-center font-medium">
    {{ ui.t('freeShipBanner') }}
  </div>

  <!-- Main Sticky Navbar -->
  <header class="sticky top-0 z-40 backdrop-blur-md bg-white/85 dark:bg-stone-950/85 border-b border-cream-300 dark:border-stone-800">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between gap-3">
      <!-- Logo -->
      <RouterLink to="/" class="flex items-center gap-2.5 group shrink-0">
        <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-brand-500 to-brand-700 text-white flex items-center justify-center text-lg shadow-sm group-hover:scale-105 transition">
          🇻🇳
        </div>
        <div class="leading-tight">
          <div class="font-bold text-base sm:text-lg text-stone-900 dark:text-white tracking-tight">
            {{ ui.t('brandName') }}
          </div>
          <div class="text-[11px] text-stone-500 dark:text-stone-400 hidden sm:block">
            {{ ui.t('brandSub') }}
          </div>
        </div>
      </RouterLink>

      <!-- Desktop Navigation -->
      <nav class="hidden md:flex items-center gap-1">
        <RouterLink
          to="/"
          class="px-3.5 py-2 rounded-lg text-sm font-medium text-stone-700 dark:text-stone-300 hover:bg-cream-200 dark:hover:bg-stone-800 transition"
          active-class="bg-brand-50 text-brand-700 dark:bg-brand-900/30 dark:text-brand-300"
        >
          {{ ui.t('navShop') }}
        </RouterLink>
        <RouterLink
          to="/track"
          class="px-3.5 py-2 rounded-lg text-sm font-medium text-stone-700 dark:text-stone-300 hover:bg-cream-200 dark:hover:bg-stone-800 transition flex items-center gap-1.5"
          active-class="bg-brand-50 text-brand-700 dark:bg-brand-900/30 dark:text-brand-300"
        >
          <PackageSearch class="w-4 h-4" />
          {{ ui.t('trackOrder') }}
        </RouterLink>
        <RouterLink
          v-if="auth.canAccessAdmin"
          to="/admin"
          class="px-3.5 py-2 rounded-lg text-sm font-semibold text-amber-700 dark:text-amber-400 bg-amber-50 dark:bg-amber-900/25 hover:bg-amber-100 dark:hover:bg-amber-900/40 transition flex items-center gap-1.5"
        >
          <ShieldCheck class="w-4 h-4" />
          {{ ui.t('adminPanel') }}
        </RouterLink>
      </nav>

      <!-- Right Controls -->
      <div class="flex items-center gap-1.5 sm:gap-2">
        <!-- Language Switcher (VI / EN / 繁中) -->
        <div class="flex items-center rounded-lg border border-cream-300 dark:border-stone-700 p-0.5 bg-cream-50 dark:bg-stone-900">
          <button
            v-for="opt in [
              { code: 'vi', label: 'VI' },
              { code: 'en', label: 'EN' },
              { code: 'zh', label: '繁中' },
            ]"
            :key="opt.code"
            @click="ui.setLang(opt.code)"
            class="px-2 py-1 rounded-md text-[11px] font-bold transition"
            :class="
              ui.lang === opt.code
                ? 'bg-brand-600 text-white shadow-xs'
                : 'text-stone-600 dark:text-stone-400 hover:text-stone-900 dark:hover:text-white'
            "
          >
            {{ opt.label }}
          </button>
        </div>

        <!-- Theme Toggle -->
        <button
          @click="ui.toggleTheme"
          class="p-2 rounded-lg border border-cream-300 dark:border-stone-700 hover:bg-cream-200 dark:hover:bg-stone-800 transition"
          aria-label="Toggle theme"
        >
          <Sun v-if="ui.dark" class="w-4 h-4 text-gold-400" />
          <Moon v-else class="w-4 h-4 text-stone-600" />
        </button>

        <!-- Cart Button -->
        <button
          @click="ui.cartOpen = true"
          class="relative flex items-center gap-2 px-3 py-2 rounded-xl bg-brand-600 hover:bg-brand-700 text-white text-sm font-semibold shadow-sm transition"
        >
          <ShoppingBag class="w-4 h-4" />
          <span class="hidden sm:inline">NT${{ cart.subtotal.toLocaleString() }}</span>
          <span
            v-if="cart.totalCount > 0"
            class="min-w-[20px] h-5 px-1.5 rounded-full bg-gold-400 text-stone-950 text-xs font-bold flex items-center justify-center"
          >
            {{ cart.totalCount }}
          </span>
        </button>

        <!-- Auth Controls (Desktop) -->
        <div class="hidden md:block relative">
          <template v-if="auth.isAuthenticated">
            <button
              @click="userMenuOpen = !userMenuOpen"
              class="flex items-center gap-2 pl-2 pr-3 py-1.5 rounded-xl border border-cream-300 dark:border-stone-700 hover:bg-cream-200 dark:hover:bg-stone-800 transition"
            >
              <img
                v-if="auth.user?.avatar_url"
                :src="auth.user.avatar_url"
                :alt="auth.user.full_name"
                referrerpolicy="no-referrer"
                class="w-7 h-7 rounded-full object-cover"
              />
              <div v-else class="w-7 h-7 rounded-full bg-brand-100 dark:bg-brand-900/50 text-brand-700 dark:text-brand-300 font-bold text-xs flex items-center justify-center uppercase">
                {{ auth.user?.full_name?.slice(0, 1) || 'U' }}
              </div>
              <div class="text-left leading-tight max-w-[120px] truncate">
                <div class="text-xs font-semibold truncate">{{ auth.user?.full_name }}</div>
                <div v-if="auth.canAccessAdmin" class="text-[10px] uppercase tracking-wider text-amber-600 dark:text-amber-400 font-bold">
                  {{ auth.user?.role }}
                </div>
              </div>
            </button>

            <div
              v-if="userMenuOpen"
              @click="userMenuOpen = false"
              class="fixed inset-0 z-40"
            ></div>
            <div
              v-if="userMenuOpen"
              class="absolute right-0 mt-2 w-56 rounded-2xl bg-white dark:bg-stone-900 shadow-xl border border-cream-300 dark:border-stone-800 py-2 z-50"
            >
              <div class="px-4 py-2 border-b border-cream-200 dark:border-stone-800">
                <p class="text-sm font-semibold truncate">{{ auth.user?.full_name }}</p>
                <p class="text-xs text-stone-500 truncate">{{ auth.user?.email }}</p>
              </div>
              <RouterLink
                to="/profile"
                @click="userMenuOpen = false"
                class="flex items-center gap-2.5 px-4 py-2.5 text-sm hover:bg-cream-100 dark:hover:bg-stone-800 transition"
              >
                <User class="w-4 h-4 text-stone-500" />
                {{ ui.t('profile') }}
              </RouterLink>
              <RouterLink
                v-if="auth.canAccessAdmin"
                to="/admin"
                @click="userMenuOpen = false"
                class="flex items-center gap-2.5 px-4 py-2.5 text-sm text-amber-600 dark:text-amber-400 font-medium hover:bg-amber-50 dark:hover:bg-amber-900/20 transition"
              >
                <ShieldCheck class="w-4 h-4" />
                {{ ui.t('adminPanel') }}
              </RouterLink>
              <button
                @click="handleLogout"
                class="w-full flex items-center gap-2.5 px-4 py-2.5 text-sm text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20 transition"
              >
                <LogOut class="w-4 h-4" />
                {{ ui.t('logout') }}
              </button>
            </div>
          </template>
          <template v-else>
            <div class="flex items-center gap-1.5">
              <RouterLink
                to="/login"
                class="px-3 py-2 rounded-xl text-sm font-medium text-stone-700 dark:text-stone-300 hover:bg-cream-200 dark:hover:bg-stone-800 transition"
              >
                {{ ui.t('login') }}
              </RouterLink>
              <RouterLink
                to="/register"
                class="px-3.5 py-2 rounded-xl text-sm font-semibold bg-stone-900 dark:bg-white text-white dark:text-stone-900 hover:opacity-90 transition"
              >
                {{ ui.t('register') }}
              </RouterLink>
            </div>
          </template>
        </div>

        <!-- Mobile Menu Button -->
        <button
          @click="mobileOpen = !mobileOpen"
          class="md:hidden p-2 rounded-lg border border-cream-300 dark:border-stone-700"
          aria-label="Menu"
        >
          <X v-if="mobileOpen" class="w-5 h-5" />
          <Menu v-else class="w-5 h-5" />
        </button>
      </div>
    </div>

    <!-- Mobile Dropdown Menu -->
    <div
      v-if="mobileOpen"
      class="md:hidden border-t border-cream-200 dark:border-stone-800 bg-white dark:bg-stone-950 px-4 py-4 space-y-2"
    >
      <RouterLink to="/" @click="mobileOpen = false" class="block px-3 py-2.5 rounded-xl font-medium hover:bg-cream-100 dark:hover:bg-stone-900">
        {{ ui.t('navShop') }}
      </RouterLink>
      <RouterLink to="/track" @click="mobileOpen = false" class="block px-3 py-2.5 rounded-xl font-medium hover:bg-cream-100 dark:hover:bg-stone-900">
        {{ ui.t('trackOrder') }}
      </RouterLink>
      <template v-if="auth.isAuthenticated">
        <RouterLink to="/profile" @click="mobileOpen = false" class="block px-3 py-2.5 rounded-xl font-medium hover:bg-cream-100 dark:hover:bg-stone-900">
          {{ ui.t('profile') }} ({{ auth.user?.full_name }})
        </RouterLink>
        <RouterLink
          v-if="auth.canAccessAdmin"
          to="/admin"
          @click="mobileOpen = false"
          class="block px-3 py-2.5 rounded-xl font-semibold text-amber-600 bg-amber-50 dark:bg-amber-900/20"
        >
          🛡️ {{ ui.t('adminPanel') }}
        </RouterLink>
        <button @click="handleLogout" class="w-full text-left px-3 py-2.5 rounded-xl font-medium text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20">
          {{ ui.t('logout') }}
        </button>
      </template>
      <template v-else>
        <div class="grid grid-cols-2 gap-2 pt-2">
          <RouterLink
            to="/login"
            @click="mobileOpen = false"
            class="text-center py-2.5 rounded-xl border border-cream-300 dark:border-stone-700 font-semibold text-sm"
          >
            {{ ui.t('login') }}
          </RouterLink>
          <RouterLink
            to="/register"
            @click="mobileOpen = false"
            class="text-center py-2.5 rounded-xl bg-brand-600 text-white font-semibold text-sm"
          >
            {{ ui.t('register') }}
          </RouterLink>
        </div>
      </template>
    </div>
  </header>
</template>
