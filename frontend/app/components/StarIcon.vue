<script setup lang="ts">
// The star a favourite is marked with. Outlined by default, filled when the
// service is starred.
defineProps<{ filled?: boolean }>()
</script>

<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    :fill="filled ? 'currentColor' : 'none'"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path d="m12 2.5 2.95 6 6.55.95-4.75 4.65 1.12 6.55L12 17.55 6.13 20.65l1.12-6.55L2.5 9.45l6.55-.95L12 2.5Z" />
  </svg>
</template>
