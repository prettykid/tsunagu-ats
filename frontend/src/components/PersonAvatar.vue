<script setup lang="ts">
defineProps<{ name: string }>()
</script>

<template>
  <span
    class="grid size-9 shrink-0 place-items-center rounded-full bg-primary/10 text-sm font-semibold text-primary"
    aria-hidden="true"
    >{{ name.charAt(0) }}</span
  >
</template>
