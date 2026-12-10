<script setup>
import { ref, onMounted } from 'vue'
import { Plus, Pencil, Trash2, X } from 'lucide-vue-next'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const auth = useAuthStore()
const ui = useUiStore()

const categories = ref([])
const loading = ref(true)
const modalOpen = ref(false)
const editingId = ref(null)
const saving = ref(false)

const form = ref({
  slug: '',
  name_vi: '',
  name_en: '',
  name_zh: '',
  emoji: '🏷️',
  sort_order: 10,
  is_active: true,
})

const quickEmojis = ['🥜', '🥭', '🍫', '☕', '👟', '✨', '🍵', '🍜', '🧴', '🎁', '🛍️', '🏷️']

async function load() {
  loading.value = true
  try {
    const res = await api.getCategories({ include_inactive: 'true' })
    categories.value = res.categories || []
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.value = {
    slug: '',
    name_vi: '',
    name_en: '',
    name_zh: '',
    emoji: '🏷️',
    sort_order: categories.value.length + 1,
    is_active: true,
  }
  modalOpen.value = true
}

function openEdit(c) {
  editingId.value = c.id
  form.value = { ...c }
  modalOpen.value = true
}

async function save() {
  saving.value = true
  try {
    const payload = {
      ...form.value,
      sort_order: Number(form.value.sort_order) || 0,
    }
    if (editingId.value) {
      await api.adminUpdateCategory(editingId.value, payload)
      ui.notify(ui.lang === 'vi' ? 'Đã cập nhật phân loại' : ui.lang === 'en' ? 'Category updated' : '分類已更新')
    } else {
      await api.adminCreateCategory(payload)
      ui.notify(ui.lang === 'vi' ? 'Đã tạo phân loại mới' : ui.lang === 'en' ? 'Category created' : '分類已新增')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    saving.value = false
  }
}

async function remove(id) {
  const msg = ui.lang === 'vi' ? 'Xóa phân loại này?' : ui.lang === 'en' ? 'Delete this category?' : '確定刪除此分類？'
  if (!confirm(msg)) return
  try {
    await api.adminDeleteCategory(id)
    ui.notify(ui.lang === 'vi' ? 'Đã xóa phân loại' : ui.lang === 'en' ? 'Category deleted' : '分類已刪除')
    await load()
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-2xl font-extrabold">
          {{ ui.lang === 'vi' ? 'Phân loại sản phẩm' : ui.lang === 'en' ? 'Product Categories' : '商品分類管理' }}
          ({{ categories.length }})
        </h2>
        <p class="text-sm text-stone-500 mt-0.5">
          {{
            ui.lang === 'vi'
              ? 'Tạo mới, sắp xếp thứ tự và dịch tên danh mục cho cả 3 ngôn ngữ.'
              : ui.lang === 'en'
              ? 'Create, reorder, and translate store categories across all 3 languages.'
              : '新增、排序並設定三語商品分類。'
          }}
        </p>
      </div>
      <button
        @click="openCreate"
        class="px-4 py-2.5 rounded-xl bg-brand-600 hover:bg-brand-700 text-white text-sm font-bold flex items-center gap-2 shadow-sm transition"
      >
        <Plus class="w-4 h-4" />
        {{ ui.lang === 'vi' ? 'Tạo phân loại mới' : ui.lang === 'en' ? 'New Category' : '新增分類' }}
      </button>
    </div>

    <div v-if="loading" class="grid sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <div v-for="n in 6" :key="n" class="h-28 rounded-2xl shimmer"></div>
    </div>

    <div v-else class="grid sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <div
        v-for="c in categories"
        :key="c.id"
        class="bg-white dark:bg-stone-900 rounded-2xl border border-cream-300 dark:border-stone-800 p-4 flex flex-col justify-between gap-3 hover:shadow-md transition"
      >
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-11 h-11 rounded-xl bg-cream-100 dark:bg-stone-800 flex items-center justify-center text-2xl shrink-0">
              {{ c.emoji || '🏷️' }}
            </div>
            <div class="min-w-0">
              <div class="font-bold text-base truncate">{{ c.name_vi }}</div>
              <div class="text-xs text-stone-500 truncate">{{ c.name_en }} • {{ c.name_zh }}</div>
            </div>
          </div>
          <span
            class="px-2 py-0.5 rounded-full text-[11px] font-bold shrink-0"
            :class="c.is_active ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300' : 'bg-stone-200 text-stone-600'"
          >
            {{ c.is_active ? 'Active' : 'Hidden' }}
          </span>
        </div>

        <div class="flex items-center justify-between pt-3 border-t border-cream-200 dark:border-stone-800 text-xs">
          <span class="text-stone-500 font-medium">
            #{{ c.sort_order }} • <strong>{{ c.product_count }}</strong> {{ ui.t('itemsUnit') }}
          </span>
          <div class="flex items-center gap-1">
            <button @click="openEdit(c)" class="p-1.5 rounded-lg hover:bg-cream-200 dark:hover:bg-stone-800 text-sky-600">
              <Pencil class="w-4 h-4" />
            </button>
            <button v-if="auth.isAdmin" @click="remove(c.id)" class="p-1.5 rounded-lg hover:bg-red-50 dark:hover:bg-red-900/30 text-red-600">
              <Trash2 class="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create / Edit Modal -->
    <Transition name="modal-pop">
      <div v-if="modalOpen" @click.self="modalOpen = false" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
        <div class="bg-white dark:bg-stone-900 rounded-3xl max-w-md w-full p-6 shadow-2xl border border-cream-300 dark:border-stone-800">
          <div class="flex items-center justify-between mb-4">
            <h3 class="font-bold text-lg">
              {{
                editingId
                  ? (ui.lang === 'vi' ? 'Chỉnh sửa phân loại' : ui.lang === 'en' ? 'Edit Category' : '編輯分類')
                  : (ui.lang === 'vi' ? 'Tạo phân loại mới' : ui.lang === 'en' ? 'Create Category' : '新增分類')
              }}
            </h3>
            <button @click="modalOpen = false" class="p-1.5 rounded-lg hover:bg-cream-100 dark:hover:bg-stone-800">
              <X class="w-5 h-5" />
            </button>
          </div>

          <form @submit.prevent="save" class="space-y-3.5 text-sm">
            <div>
              <label class="block text-xs font-semibold text-stone-500 mb-1">Icon / Emoji</label>
              <div class="flex flex-wrap gap-1.5 mb-2">
                <button
                  v-for="em in quickEmojis"
                  :key="em"
                  type="button"
                  @click="form.emoji = em"
                  class="w-8 h-8 rounded-lg border flex items-center justify-center text-base transition"
                  :class="form.emoji === em ? 'border-brand-600 bg-brand-50 dark:bg-brand-900/30' : 'border-cream-300 dark:border-stone-700'"
                >
                  {{ em }}
                </button>
              </div>
            </div>

            <div>
              <label class="block text-xs font-semibold text-stone-500 mb-1">Tên Tiếng Việt (VI) *</label>
              <input v-model="form.name_vi" required placeholder="VD: Trà & Thảo mộc" class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-stone-500 mb-1">English Name (EN)</label>
              <input v-model="form.name_en" placeholder="e.g. Tea & Herbs" class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-stone-500 mb-1">繁體中文名稱 (ZH)</label>
              <input v-model="form.name_zh" placeholder="例如：越南茶飲" class="w-full px-3.5 py-2.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700" />
            </div>

            <div class="grid grid-cols-2 gap-3 items-center">
              <div>
                <label class="block text-xs font-semibold text-stone-500 mb-1">{{ ui.lang === 'vi' ? 'Thứ tự hiển thị' : 'Sort Order' }}</label>
                <input v-model.number="form.sort_order" type="number" class="w-full px-3.5 py-2 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700" />
              </div>
              <label class="flex items-center gap-2 cursor-pointer pt-5">
                <input type="checkbox" v-model="form.is_active" class="accent-brand-600" />
                <span class="font-medium">Active</span>
              </label>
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
    </Transition>
  </div>
</template>
