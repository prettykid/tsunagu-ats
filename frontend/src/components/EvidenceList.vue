<script setup lang="ts">
import type { RequirementKind, Verdict } from '../api/client'
import VerdictTag from './VerdictTag.vue'

defineProps<{
  items: {
    requirementId: number
    kind?: RequirementKind
    text: string
    verdict: Verdict
    evidence: string
    /** 根拠が書かれている経歴の期間 */
    period?: string
  }[]
}>()
</script>

<template>
  <ul>
    <li v-for="i in items" :key="i.requirementId" class="flex items-start gap-3 py-1.5">
      <VerdictTag :verdict="i.verdict" />
      <div class="text-sm">
        <span v-if="i.kind" class="text-muted">{{ i.kind === 'must' ? '必須：' : '歓迎：' }}</span>{{ i.text }}
        <p class="text-muted">{{ i.evidence ? `「${i.evidence}」` : '判断できる記載がありません。' }}<template v-if="i.period">（{{ i.period }}）</template></p>
      </div>
    </li>
  </ul>
</template>
