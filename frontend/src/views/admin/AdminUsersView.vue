<script setup>
import { ref, onMounted } from 'vue'
import { ShieldAlert, UserPlus, Crown, X } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const auth = useAuthStore()
const ui = useUiStore()
const users = ref([])

const modalOpen = ref(false)
const saving = ref(false)
const form = ref({
  email: '',
  full_name: '',
  role: 'admin',
  password: '',
})

async function load() {
  try {
    const res = await api.adminListUsers()
    users.value = res.users || []
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

function openAddModal() {
  form.value = {
    email: '',
    full_name: '',
    role: auth.isSuperAdmin ? 'admin' : 'staff',
    password: '',
  }
  modalOpen.value = true
}

async function submitAddUser() {
  saving.value = true
  try {
    const res = await api.adminCreateOrGrantUser({
      email: form.value.email.trim(),
      full_name: form.value.full_name.trim(),
      role: form.value.role,
      password: form.value.password.trim(),
    })
    ui.notify(
      res.created
        ? (ui.lang === 'vi' ? `Đã thêm ${res.user.email} (${res.user.role})` : `Added ${res.user.email} (${res.user.role})`)
        : (ui.lang === 'vi' ? `Đã cấp quyền ${res.user.role} cho ${res.user.email}` : `Updated ${res.user.email} to ${res.user.role}`)
    )
    modalOpen.value = false
    await load()
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    saving.value = false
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

function canEditTarget(u) {
  if (u.is_super_admin) return false
  if (u.id === auth.user?.id) return false
  if (u.role === 'admin' && !auth.isSuperAdmin) return false
  return true
}

onMounted(load)
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-2xl font-extrabold">{{ ui.t('usersRbacTitle') }}</h2>
        <p class="text-sm text-stone-500 mt-1 flex items-center gap-1.5">
          <ShieldAlert class="w-4 h-4 text-amber-600 shrink-0" />
          {{ ui.t('usersRbacNote') }}
        </p>
      </div>

      <button
        @click="openAddModal"
        class="px-4 py-2.5 rounded-xl bg-brand-600 hover:bg-brand-700 text-white text-sm font-bold flex items-center gap-2 shadow-sm transition"
      >
        <UserPlus class="w-4 h-4" />
        <span>
          {{
            auth.isSuperAdmin
              ? (ui.lang === 'vi' ? 'Thêm Admin / Staff' : ui.lang === 'en' ? 'Add Admin / Staff' : '新增管理員 / 員工')
              : (ui.lang === 'vi' ? 'Thêm nhân viên (Staff)' : ui.lang === 'en' ? 'Add Staff' : '新增員工')
          }}
        </span>
      </button>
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
              <th class="px-4 py-3 text-left">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-cream-200 dark:divide-stone-800">
            <tr v-for="u in users" :key="u.id">
              <td class="px-4 py-3 font-mono text-xs text-stone-400">#{{ u.id }}</td>
              <td class="px-4 py-3">
                <div class="flex items-center gap-2">
                  <span class="font-semibold">{{ u.full_name }}</span>
                  <span
                    v-if="u.is_super_admin"
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-amber-100 dark:bg-amber-900/40 text-amber-800 dark:text-amber-300 text-[10px] font-extrabold uppercase"
                  >
                    <Crown class="w-3 h-3" /> Super Admin
                  </span>
                </div>
                <div class="text-xs text-stone-500">{{ u.email }}</div>
              </td>
              <td class="px-4 py-3 text-stone-500">{{ u.phone || '-' }}</td>
              <td class="px-4 py-3">
                <select
                  :value="u.role"
                  :disabled="!canEditTarget(u)"
                  @change="updateUser(u, { role: $event.target.value })"
                  class="px-3 py-1.5 rounded-xl bg-cream-50 dark:bg-stone-800 border border-cream-300 dark:border-stone-700 text-xs font-bold uppercase disabled:opacity-50"
                >
                  <option value="customer">Customer</option>
                  <option value="staff">Staff</option>
                  <option v-if="auth.isSuperAdmin || u.role === 'admin'" value="admin">Admin</option>
                </select>
              </td>
              <td class="px-4 py-3">
                <button
                  :disabled="!canEditTarget(u)"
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

    <!-- Add / Grant Admin Modal -->
    <div v-if="modalOpen" @click.self="modalOpen = false" class="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4">
      <div class="bg-white dark:bg-stone-900 rounded-3xl max-w-md w-full p-6 shadow-2xl border border-cream-300 dark:border-stone-800">
        <div class="flex items-center justify-between mb-4">
          <h3 class="font-bold text-lg">
            {{
              auth.isSuperAdmin
                ? (ui.lang === 'vi' ? 'Cấp quyền Admin / Nhân viên' : ui.lang === 'en' ? 'Add / Grant Admin or Staff' : '新增或指派管理員 / 員工')
                : (ui.lang === 'vi' ? 'Thêm nhân viên (Staff)' : ui.lang === 'en' ? 'Add Staff Member' : '新增員工')
            }}
          </h3>
          <button @click="modalOpen = false" class="p-1.5 rounded-lg hover:bg-cream-100 dark:hover:bg-stone-800">
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="submitAddUser" class="space-y-3.5 text-sm">
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1">Email / Gmail *</label>
            <input
              v-model="form.email"
              type="email"
              required
              placeholder="colleague@gmail.com"
              class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.t('fullName') }}</label>
            <input
              v-model="form.full_name"
              type="text"
              placeholder="Nguyen Van A"
              class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1">Role *</label>
            <select
              v-model="form.role"
              class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 font-semibold"
            >
              <option v-if="auth.isSuperAdmin" value="admin">Admin</option>
              <option value="staff">Staff</option>
              <option value="customer">Customer</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1">
              {{ ui.lang === 'vi' ? 'Mật khẩu tạm (để trống nếu họ đăng nhập bằng Google)' : ui.lang === 'en' ? 'Temporary Password (leave blank for Google Sign-In)' : '臨時密碼（若使用 Google 登入可留空）' }}
            </label>
            <input
              v-model="form.password"
              type="password"
              minlength="6"
              placeholder="••••••••"
              class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700"
            />
          </div>

          <div class="pt-3 flex justify-end gap-2">
            <button type="button" @click="modalOpen = false" class="px-4 py-2 rounded-xl border border-cream-300 dark:border-stone-700 font-semibold">
              {{ ui.t('cancel') }}
            </button>
            <button type="submit" :disabled="saving" class="px-5 py-2 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-bold">
              {{ saving ? '...' : ui.t('save') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
