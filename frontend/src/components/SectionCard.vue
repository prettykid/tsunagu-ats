<script setup lang="ts">
defineProps<{ title: string; count?: string; note?: string; flush?: boolean }>()
</script>

<template>
  <UCard :ui="{ body: flush ? 'p-0 sm:p-0' : '' }">
    <template #header>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="font-semibold">
          {{ title }}<span v-if="count" class="font-normal text-muted">（{{ count }}）</span>
        </h2>
        <slot name="actions" />
      </div>
      <p v-if="note" class="mt-0.5 text-sm text-muted">{{ note }}</p>
    </template>
    <slot />
  </UCard>
</template>
