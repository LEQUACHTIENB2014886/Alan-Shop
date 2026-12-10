import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { messages } from '@/i18n/messages'

const SUPPORTED_LANGS = ['vi', 'en', 'zh']

export const useUiStore = defineStore('ui', () => {
  const savedLang = localStorage.getItem('alan_lang')
  const lang = ref(SUPPORTED_LANGS.includes(savedLang) ? savedLang : 'vi')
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
    if (!SUPPORTED_LANGS.includes(l)) return
    lang.value = l
    localStorage.setItem('alan_lang', l)
    document.documentElement.lang = l === 'zh' ? 'zh-Hant' : l
  }

  function toggleLang() {
    const idx = SUPPORTED_LANGS.indexOf(lang.value)
    setLang(SUPPORTED_LANGS[(idx + 1) % SUPPORTED_LANGS.length])
  }

  const t = computed(() => (key, vars = null) => {
    const dict = messages[lang.value] || messages.vi
    let str = dict[key] ?? messages.vi[key] ?? key
    if (vars) {
      for (const [k, v] of Object.entries(vars)) {
        str = str.replaceAll(`{${k}}`, String(v))
      }
    }
    return str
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
