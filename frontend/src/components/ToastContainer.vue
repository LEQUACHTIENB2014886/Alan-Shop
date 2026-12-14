<script setup>
import { useUiStore } from '@/stores/ui'
import { CheckCircle2, AlertCircle } from 'lucide-vue-next'

const ui = useUiStore()
</script>

<template>
  <TransitionGroup
    name="toast"
    tag="div"
    class="fixed bottom-20 md:bottom-5 right-3 sm:right-5 z-[60] flex flex-col gap-2 max-w-sm w-[calc(100vw-1.5rem)] pointer-events-none"
  >
    <div
      v-for="toast in ui.toasts"
      :key="toast.id"
      class="pointer-events-auto flex items-center gap-2.5 px-4 py-3 rounded-2xl shadow-xl border text-sm font-medium backdrop-blur-md"
      :class="
        toast.type === 'error'
          ? 'bg-red-600/95 text-white border-red-500'
          : 'bg-stone-900/95 dark:bg-white/95 text-white dark:text-stone-900 border-stone-700 dark:border-stone-200'
      "
    >
      <AlertCircle v-if="toast.type === 'error'" class="w-4 h-4 shrink-0" />
      <CheckCircle2 v-else class="w-4 h-4 text-emerald-400 dark:text-emerald-600 shrink-0" />
      <span>{{ toast.message }}</span>
    </div>
  </TransitionGroup>
</template>
