<script setup lang="ts">
defineProps<{ message: string }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <UAlert
    color="error"
    variant="subtle"
    role="alert"
    :title="message"
    :actions="[{ label: '再読み込み', color: 'neutral', variant: 'outline', onClick: () => $emit('retry') }]"
  />
</template>
