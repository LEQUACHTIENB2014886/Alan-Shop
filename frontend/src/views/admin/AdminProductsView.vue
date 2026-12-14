<script setup>
import { ref, computed, onMounted } from 'vue'
import { Plus, Pencil, Trash2, Search, X, Upload } from 'lucide-vue-next'
import { api } from '@/services/api'
import { compressProductImage } from '@/utils/imageCompress'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const auth = useAuthStore()
const ui = useUiStore()

const products = ref([])
const search = ref('')
const modalOpen = ref(false)
const editingId = ref(null)
const uploadingImg = ref(false)

const form = ref({
  category: '堅果',
  emoji: '🛍️',
  name: '',
  spec: '',
  description: '',
  price: 0,
  stock: 50,
  image_url: '',
  is_active: true,
  is_featured: false,
})

const categories = ref([])

function catDisplayName(c) {
  if (ui.lang === 'en') return c.name_en || c.name_vi
  if (ui.lang === 'zh') return c.name_zh || c.name_vi
  return c.name_vi
}

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  if (!q) return products.value
  return products.value.filter(
    (p) => p.name.toLowerCase().includes(q) || p.category.toLowerCase().includes(q)
  )
})

async function load() {
  try {
    const [prodRes, catRes] = await Promise.all([
      api.getProducts({ include_inactive: 'true' }),
      api.getCategories({ include_inactive: 'true' }),
    ])
    products.value = prodRes.products || []
    categories.value = catRes.categories || []
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

function openCreate() {
  editingId.value = null
  form.value = {
    category: categories.value[0]?.slug || '堅果',
    emoji: '🛍️',
    name: '',
    spec: '',
    description: '',
    price: 200,
    stock: 50,
    image_url: '',
    is_active: true,
    is_featured: false,
  }
  modalOpen.value = true
}

function openEdit(p) {
  editingId.value = p.id
  form.value = { ...p }
  modalOpen.value = true
}

async function handleImageUpload(e) {
  const file = e.target.files?.[0]
  if (!file) return
  uploadingImg.value = true
  try {
    const optimized = await compressProductImage(file, { maxDimension: 800, quality: 0.82 })
    const res = await api.adminUploadImage(optimized)
    form.value.image_url = res.url
    const kb = Math.max(1, Math.round((res.size_bytes || optimized.size) / 1024))
    ui.notify(`${ui.t('imageSavedNeon')} (${kb} KB)`)
  } catch (err) {
    ui.notify(err.message, 'error')
  } finally {
    uploadingImg.value = false
    e.target.value = ''
  }
}

async function save() {
  try {
    const payload = {
      ...form.value,
      price: Number(form.value.price) || 0,
      stock: Number(form.value.stock) || 0,
    }
    if (editingId.value) {
      await api.adminUpdateProduct(editingId.value, payload)
      ui.notify(ui.t('productUpdated'))
    } else {
      await api.adminCreateProduct(payload)
      ui.notify(ui.t('productCreated'))
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    ui.notify(err.message, 'error')
  }
}

async function remove(id) {
  if (!confirm(ui.t('confirmDeleteProduct'))) return
  try {
    await api.adminDeleteProduct(id)
    ui.notify(ui.t('productDeleted'))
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
      <h2 class="text-2xl font-extrabold">{{ ui.t('adminProducts') }} ({{ products.length }})</h2>
      <button
        @click="openCreate"
        class="px-4 py-2.5 rounded-xl bg-brand-600 hover:bg-brand-700 text-white text-sm font-bold flex items-center gap-2 shadow-sm transition"
      >
        <Plus class="w-4 h-4" />
        {{ ui.t('addProduct') }}
      </button>
    </div>

    <div class="relative max-w-md">
      <Search class="w-4 h-4 text-stone-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
      <input
        v-model="search"
        type="text"
        placeholder="Search product..."
        class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-white dark:bg-stone-900 border border-cream-300 dark:border-stone-800 text-sm"
      />
    </div>

    <!-- Mobile Product Cards (< sm) -->
    <div class="sm:hidden space-y-3">
      <div
        v-for="p in filtered"
        :key="p.id"
        class="bg-white dark:bg-stone-900 rounded-2xl border border-cream-300 dark:border-stone-800 p-3.5 flex items-center gap-3"
      >
        <div class="w-14 h-14 rounded-xl overflow-hidden bg-cream-100 dark:bg-stone-800 flex items-center justify-center shrink-0">
          <img v-if="p.image_url" :src="p.image_url" class="w-full h-full object-cover" />
          <span v-else class="text-2xl">{{ p.emoji }}</span>
        </div>
        <div class="flex-1 min-w-0">
          <div class="font-bold text-sm truncate">{{ p.name }}</div>
          <div class="text-xs text-stone-500 truncate">{{ p.category }} • Stock: {{ p.stock }}</div>
          <div class="font-extrabold text-sm text-brand-600 mt-0.5">NT${{ p.price.toLocaleString() }}</div>
        </div>
        <div class="flex flex-col gap-1 shrink-0">
          <button @click="openEdit(p)" class="p-2 rounded-xl bg-sky-50 dark:bg-sky-900/30 text-sky-600">
            <Pencil class="w-4 h-4" />
          </button>
          <button v-if="auth.isAdmin" @click="remove(p.id)" class="p-2 rounded-xl bg-red-50 dark:bg-red-900/30 text-red-600">
            <Trash2 class="w-4 h-4" />
          </button>
        </div>
      </div>
    </div>

    <!-- Desktop Product Table (>= sm) -->
    <div class="hidden sm:block bg-white dark:bg-stone-900 rounded-2xl border border-cream-300 dark:border-stone-800 overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-cream-50 dark:bg-stone-950 text-xs text-stone-500 uppercase">
            <tr>
              <th class="px-4 py-3 text-left">Product</th>
              <th class="px-4 py-3 text-left">Category</th>
              <th class="px-4 py-3 text-left">Price</th>
              <th class="px-4 py-3 text-left">Stock</th>
              <th class="px-4 py-3 text-left">Status</th>
              <th class="px-4 py-3 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-cream-200 dark:divide-stone-800">
            <tr v-for="p in filtered" :key="p.id" class="hover:bg-cream-50/50 dark:hover:bg-stone-800/40">
              <td class="px-4 py-3">
                <div class="flex items-center gap-3">
                  <div class="w-10 h-10 rounded-lg overflow-hidden bg-cream-100 dark:bg-stone-800 flex items-center justify-center shrink-0">
                    <img v-if="p.image_url" :src="p.image_url" class="w-full h-full object-cover" />
                    <span v-else>{{ p.emoji }}</span>
                  </div>
                  <div>
                    <div class="font-semibold">{{ p.name }}</div>
                    <div class="text-xs text-stone-500">{{ p.spec }}</div>
                  </div>
                </div>
              </td>
              <td class="px-4 py-3 whitespace-nowrap">{{ p.category }}</td>
              <td class="px-4 py-3 font-bold text-brand-600 whitespace-nowrap">NT${{ p.price.toLocaleString() }}</td>
              <td class="px-4 py-3">{{ p.stock }}</td>
              <td class="px-4 py-3">
                <span
                  class="px-2 py-0.5 rounded-full text-xs font-bold"
                  :class="p.is_active ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300' : 'bg-stone-200 text-stone-600'"
                >
                  {{ p.is_active ? 'Active' : 'Hidden' }}
                </span>
              </td>
              <td class="px-4 py-3 text-right whitespace-nowrap">
                <button @click="openEdit(p)" class="p-2 rounded-lg hover:bg-cream-200 dark:hover:bg-stone-700 text-sky-600">
                  <Pencil class="w-4 h-4" />
                </button>
                <button
                  v-if="auth.isAdmin"
                  @click="remove(p.id)"
                  class="p-2 rounded-lg hover:bg-red-50 dark:hover:bg-red-900/30 text-red-600"
                >
                  <Trash2 class="w-4 h-4" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="modalOpen" @click.self="modalOpen = false" class="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4">
      <div class="bg-white dark:bg-stone-900 rounded-3xl max-w-lg w-full p-6 shadow-2xl border border-cream-300 dark:border-stone-800 max-h-[90vh] overflow-y-auto">
        <div class="flex items-center justify-between mb-4">
          <h3 class="font-bold text-lg">{{ editingId ? ui.t('editProduct') : ui.t('createProduct') }}</h3>
          <button @click="modalOpen = false" class="p-1.5 rounded-lg hover:bg-cream-100 dark:hover:bg-stone-800">
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="save" class="space-y-3.5 text-sm">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-stone-500 mb-1">Category</label>
              <select v-model="form.category" class="w-full px-3 py-2 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700">
                <option v-for="c in categories" :key="c.id" :value="c.slug">{{ c.emoji }} {{ catDisplayName(c) }}</option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-semibold text-stone-500 mb-1">Emoji</label>
              <input v-model="form.emoji" class="w-full px-3 py-2 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700" />
            </div>
          </div>
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1">Product Name *</label>
            <input v-model="form.name" required class="w-full px-3 py-2 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1">Spec / Weight</label>
            <input v-model="form.spec" class="w-full px-3 py-2 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-stone-500 mb-1">Price (NT$)</label>
              <input v-model.number="form.price" type="number" min="0" class="w-full px-3 py-2 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-stone-500 mb-1">Stock</label>
              <input v-model.number="form.stock" type="number" min="0" class="w-full px-3 py-2 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700" />
            </div>
          </div>
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1.5">
              {{ ui.t('productImageLabel') }}
            </label>
            <div class="flex items-center gap-3">
              <div class="w-16 h-16 rounded-xl overflow-hidden bg-cream-100 dark:bg-stone-800 border border-cream-300 dark:border-stone-700 flex items-center justify-center shrink-0">
                <img v-if="form.image_url" :src="form.image_url" class="w-full h-full object-cover" />
                <span v-else class="text-2xl">{{ form.emoji || '🛍️' }}</span>
              </div>
              <div class="flex-1 space-y-2">
                <label class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-stone-900 dark:bg-white text-white dark:text-stone-900 text-xs font-bold cursor-pointer hover:opacity-90 transition">
                  <Upload class="w-3.5 h-3.5" />
                  <span>{{ uploadingImg ? 'Uploading...' : ui.t('uploadToNeon') }}</span>
                  <input type="file" accept="image/*" class="hidden" :disabled="uploadingImg" @change="handleImageUpload" />
                </label>
                <input
                  v-model="form.image_url"
                  placeholder="https://..."
                  class="w-full px-3 py-1.5 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700 text-xs"
                />
              </div>
            </div>
          </div>
          <div>
            <label class="block text-xs font-semibold text-stone-500 mb-1">Description</label>
            <textarea v-model="form.description" rows="2" class="w-full px-3 py-2 rounded-xl bg-cream-50 dark:bg-stone-950 border border-cream-300 dark:border-stone-700"></textarea>
          </div>
          <div class="flex items-center gap-6 pt-1">
            <label class="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="form.is_active" class="accent-brand-600" />
              <span>Active</span>
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="form.is_featured" class="accent-brand-600" />
              <span>Featured</span>
            </label>
          </div>
          <div class="pt-3 flex justify-end gap-2">
            <button type="button" @click="modalOpen = false" class="px-4 py-2 rounded-xl border border-cream-300 dark:border-stone-700 font-semibold">Cancel</button>
            <button type="submit" class="px-5 py-2 rounded-xl bg-brand-600 hover:bg-brand-700 text-white font-bold">Save</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
