<script setup>
import { ref, onMounted } from 'vue'
import { ShieldAlert } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const auth = useAuthStore()
const ui = useUiStore()
const users = ref([])

async function load() {
  try {
    const res = await api.adminListUsers()
    users.value = res.users || []
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

async function updateUser(u, changes) {
  try {
    const payload = {
      role: changes.role ?? u.role,
      is_active: changes.is_active ?? u.is_active,
    }
    const res = await api.adminUpdateUser(u.id, payload)
    Object.assign(u, res.user)
    ui.notify(`Updated ${u.email} (${u.role})`)
  } catch (err) {
    ui.notify(err.message, 'error')
    await load()
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-5">
    <div>
      <h2 class="text-2xl font-extrabold">{{ ui.lang === 'vi' ? 'Quản lý tài khoản & Phân quyền (RBAC)' : '帳號與權限管理 (RBAC)' }}</h2>
      <p class="text-sm text-stone-500 mt-1 flex items-center gap-1.5">
        <ShieldAlert class="w-4 h-4 text-amber-600" />
        {{ ui.lang === 'vi'
          ? 'Chỉ Admin mới có quyền thay đổi vai trò (Customer / Staff / Admin) và khóa/mở tài khoản.'
          : '僅系統管理員 (Admin) 可變更角色權限與停用/啟用帳號。' }}
      </p>
    </div>

    <div class="bg-white dark:bg-stone-900 rounded-2xl border border-cream-300 dark:border-stone-800 overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-cream-50 dark:bg-stone-950 text-xs text-stone-500 uppercase">
            <tr>
              <th class="px-4 py-3 text-left">ID</th>
              <th class="px-4 py-3 text-left">User</th>
              <th class="px-4 py-3 text-left">Phone</th>
              <th class="px-4 py-3 text-left">Role</th>
              <th class="px-4 py-3 text-left">Account Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-cream-200 dark:divide-stone-800">
            <tr v-for="u in users" :key="u.id">
              <td class="px-4 py-3 font-mono text-xs text-stone-400">#{{ u.id }}</td>
              <td class="px-4 py-3">
                <div class="font-semibold">{{ u.full_name }}</div>
                <div class="text-xs text-stone-500">{{ u.email }}</div>
              </td>
              <td class="px-4 py-3 text-stone-500">{{ u.phone || '-' }}</td>
              <td class="px-4 py-3">
                <select
                  :value="u.role"
                  :disabled="u.id === auth.user?.id"
                  @change="updateUser(u, { role: $event.target.value })"
                  class="px-3 py-1.5 rounded-xl bg-cream-50 dark:bg-stone-800 border border-cream-300 dark:border-stone-700 text-xs font-bold uppercase disabled:opacity-50"
                >
                  <option value="customer">Customer</option>
                  <option value="staff">Staff</option>
                  <option value="admin">Admin</option>
                </select>
              </td>
              <td class="px-4 py-3">
                <button
                  :disabled="u.id === auth.user?.id"
                  @click="updateUser(u, { is_active: !u.is_active })"
                  class="px-3 py-1 rounded-full text-xs font-bold transition disabled:opacity-50"
                  :class="
                    u.is_active
                      ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                      : 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
                  "
                >
                  {{ u.is_active ? 'Active' : 'Locked' }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
