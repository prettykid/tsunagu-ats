<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { aiInfo, aiMethod, loadAiInfo, methodLabel } from '../aiMethod'

const options = computed(() => [
  { value: 'keyword', label: methodLabel.keyword },
  { value: 'recorded', label: methodLabel.recorded, disabled: !aiInfo.value?.recorded },
  { value: 'ai', label: methodLabel.ai, disabled: !aiInfo.value?.available },
])

onMounted(() => loadAiInfo().catch(() => undefined))
</script>

<template>
  <div v-if="aiInfo" class="method w-full text-xs">
    <URadioGroup v-model="aiMethod" legend="読み取り・判定の方法" :items="options" size="sm" />
    <p class="mt-2 text-muted">
      <template v-if="aiMethod === 'keyword'">AIを使わない簡易な判定です。</template>
      <template v-else-if="aiMethod === 'recorded'">以前に{{ aiInfo.recordedModel.replace('recorded:', '') }}が返した結果を使います。</template>
      <template v-else>{{ aiInfo.model }}を呼び出します。</template>
    </p>
    <p v-if="!aiInfo.available" class="mt-1 text-muted">APIキーがないため、AIは選べません。</p>
  </div>
</template>
