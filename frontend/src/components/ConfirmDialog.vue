<script setup lang="ts">
import { answer, pending } from '../confirm'
</script>

<template>
  <UModal
    :open="pending !== undefined"
    :title="pending?.title"
    :description="pending?.message"
    @update:open="(open) => open || answer(false)"
  >
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="outline" @click="answer(false)">キャンセル</UButton>
        <UButton :color="pending?.danger ? 'error' : 'primary'" @click="answer(true)">{{ pending?.confirmLabel }}</UButton>
      </div>
    </template>
  </UModal>
</template>
