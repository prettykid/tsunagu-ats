<script setup lang="ts">
import type { Verdict } from '../api/client'
import { verdictLabel } from '../labels'

defineProps<{ verdict: Verdict }>()
</script>

<template>
  <span :class="['verdict', verdict]">{{ verdictLabel[verdict] }}</span>
</template>

<style scoped>
.verdict {
  display: inline-block;
  padding: 0 8px;
  border: 1px solid currentColor;
  border-radius: 4px;
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
}
.met {
  color: #14804a;
}
.unmet {
  color: #b42318;
}
.unknown {
  color: #8a6100;
}
</style>
