import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

import HomeView from '@/views/HomeView.vue'
import CheckoutView from '@/views/CheckoutView.vue'
import VNPayReturnView from '@/views/VNPayReturnView.vue'
import LoginView from '@/views/LoginView.vue'
import RegisterView from '@/views/RegisterView.vue'
import ForgotPasswordView from '@/views/ForgotPasswordView.vue'
import ProfileView from '@/views/ProfileView.vue'
import TrackOrderView from '@/views/TrackOrderView.vue'

import AdminLayout from '@/views/admin/AdminLayout.vue'
import AdminDashboardView from '@/views/admin/AdminDashboardView.vue'
import AdminCategoriesView from '@/views/admin/AdminCategoriesView.vue'
import AdminProductsView from '@/views/admin/AdminProductsView.vue'
import AdminOrdersView from '@/views/admin/AdminOrdersView.vue'
import AdminUsersView from '@/views/admin/AdminUsersView.vue'

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior() {
    return { top: 0 }
  },
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/checkout', name: 'checkout', component: CheckoutView },
    { path: '/payment/vnpay-return', name: 'vnpay-return', component: VNPayReturnView },
    { path: '/track', name: 'track', component: TrackOrderView },
    { path: '/login', name: 'login', component: LoginView, meta: { guestOnly: true } },
    { path: '/register', name: 'register', component: RegisterView, meta: { guestOnly: true } },
    { path: '/forgot-password', name: 'forgot-password', component: ForgotPasswordView, meta: { guestOnly: true } },
    { path: '/reset-password', name: 'reset-password', component: ForgotPasswordView, meta: { guestOnly: true } },
    { path: '/profile', name: 'profile', component: ProfileView, meta: { requiresAuth: true } },
    {
      path: '/admin',
      component: AdminLayout,
      meta: { requiresAuth: true, roles: ['admin', 'staff'] },
      children: [
        { path: '', name: 'admin-dashboard', component: AdminDashboardView },
        { path: 'categories', name: 'admin-categories', component: AdminCategoriesView },
        { path: 'products', name: 'admin-products', component: AdminProductsView },
        { path: 'orders', name: 'admin-orders', component: AdminOrdersView },
        {
          path: 'users',
          name: 'admin-users',
          component: AdminUsersView,
          meta: { roles: ['admin'] },
        },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()

  if (!auth.initialized) {
    await auth.initSession()
  }

  if (to.meta.guestOnly && auth.isAuthenticated) {
    return '/'
  }

  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  const requiredRoles = to.matched.flatMap((r) => r.meta.roles || [])
  if (requiredRoles.length > 0) {
    // Use the most specific route's roles if defined
    const leafRoles = to.meta.roles || requiredRoles
    if (!leafRoles.includes(auth.user?.role)) {
      return '/'
    }
  }
})

export default router
