import { defineStore } from 'pinia'
import { ref, computed, watch } from 'vue'

export const useCartStore = defineStore('cart', () => {
  const items = ref(JSON.parse(localStorage.getItem('alan_cart') || '[]'))

  watch(
    items,
    (val) => {
      localStorage.setItem('alan_cart', JSON.stringify(val))
    },
    { deep: true }
  )

  const totalCount = computed(() => items.value.reduce((s, i) => s + i.quantity, 0))
  const subtotal = computed(() => items.value.reduce((s, i) => s + i.price * i.quantity, 0))

  function getQty(productId) {
    const found = items.value.find((i) => i.id === productId)
    return found ? found.quantity : 0
  }

  function addItem(product, qty = 1) {
    const existing = items.value.find((i) => i.id === product.id)
    if (existing) {
      existing.quantity += qty
    } else {
      items.value.push({
        id: product.id,
        name: product.name,
        price: product.price,
        spec: product.spec,
        emoji: product.emoji,
        image_url: product.image_url,
        category: product.category,
        quantity: qty,
      })
    }
  }

  function updateQty(productId, qty) {
    if (qty <= 0) {
      items.value = items.value.filter((i) => i.id !== productId)
      return
    }
    const existing = items.value.find((i) => i.id === productId)
    if (existing) existing.quantity = qty
  }

  function removeItem(productId) {
    items.value = items.value.filter((i) => i.id !== productId)
  }

  function clear() {
    items.value = []
  }

  return { items, totalCount, subtotal, getQty, addItem, updateQty, removeItem, clear }
})
