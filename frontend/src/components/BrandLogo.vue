<script setup>
defineProps({
  size: {
    type: String,
    default: 'w-10 h-10',
  },
})
</script>

<template>
  <img
    src="/favicon.svg"
    alt="Alan Shop Logo"
    :class="[size, 'rounded-xl shadow-sm select-none shrink-0']"
  />
</template>
