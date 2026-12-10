import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { messages } from '@/i18n/messages'

export const useUiStore = defineStore('ui', () => {
  const lang = ref(localStorage.getItem('alan_lang') || 'vi')
  const dark = ref(localStorage.getItem('alan_theme') === 'dark')
  const cartOpen = ref(false)
  const toasts = ref([])

  function applyTheme() {
    document.documentElement.classList.toggle('dark', dark.value)
  }
  applyTheme()

  function toggleTheme() {
    dark.value = !dark.value
    localStorage.setItem('alan_theme', dark.value ? 'dark' : 'light')
    applyTheme()
  }

  function setLang(l) {
    lang.value = l
    localStorage.setItem('alan_lang', l)
  }

  function toggleLang() {
    setLang(lang.value === 'vi' ? 'zh' : 'vi')
  }

  const t = computed(() => (key) => {
    const dict = messages[lang.value] || messages.vi
    return dict[key] ?? key
  })

  function notify(message, type = 'success') {
    const id = Date.now() + Math.random()
    toasts.value.push({ id, message, type })
    setTimeout(() => {
      toasts.value = toasts.value.filter((x) => x.id !== id)
    }, 3200)
  }

  return { lang, dark, cartOpen, toasts, t, toggleTheme, setLang, toggleLang, notify }
})
