<script setup lang="ts">
import type { RequirementKind, Verdict } from '../api/client'
import VerdictTag from './VerdictTag.vue'

defineProps<{
  items: { requirementId: number; kind?: RequirementKind; text: string; verdict: Verdict; evidence: string }[]
}>()
</script>

<template>
  <ul>
    <li v-for="i in items" :key="i.requirementId">
      <VerdictTag :verdict="i.verdict" />
      <div>
        <span v-if="i.kind" class="muted">{{ i.kind === 'must' ? '必須：' : '歓迎：' }}</span>{{ i.text }}
        <p class="muted">{{ i.evidence ? `「${i.evidence}」` : '経歴に記載がありません。' }}</p>
      </div>
    </li>
  </ul>
</template>

<style scoped>
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 6px 0;
}
p {
  font-size: 14px;
}
</style>
