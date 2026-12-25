<script setup lang="ts">
import type { Verdict } from '../api/client'
import { verdictLabel } from '../labels'

defineProps<{ verdict: Verdict }>()
const color = { met: 'success', unmet: 'error', unknown: 'warning' } as const
</script>

<template>
  <UBadge :class="['verdict', verdict, verdict === 'unknown' && 'text-amber-700']" :color="color[verdict]" variant="subtle" class="shrink-0 font-bold">
    {{ verdictLabel[verdict] }}
  </UBadge>
</template>
