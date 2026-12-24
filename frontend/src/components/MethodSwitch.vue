<script setup lang="ts">
import { ElRadioButton, ElRadioGroup } from 'element-plus'
import { onMounted } from 'vue'
import { aiInfo, aiMethod, loadAiInfo, methodLabel } from '../aiMethod'

onMounted(() => loadAiInfo().catch(() => undefined))
</script>

<template>
  <div v-if="aiInfo" class="method">
    <p id="method-label">読み取り・判定の方法</p>
    <ElRadioGroup v-model="aiMethod" size="small" aria-labelledby="method-label">
      <ElRadioButton value="ai" :disabled="!aiInfo.available">{{ methodLabel.ai }}</ElRadioButton>
      <ElRadioButton value="keyword">{{ methodLabel.keyword }}</ElRadioButton>
    </ElRadioGroup>
    <p class="muted">
      <template v-if="!aiInfo.available">APIキーがないため、AIは選べません。</template>
      <template v-else-if="aiMethod === 'ai'">{{ aiInfo.model }}を使います。</template>
      <template v-else>AIを呼び出しません。動作確認用です。</template>
    </p>
  </div>
</template>

<style scoped>
.method {
  padding: 16px;
  margin-top: 16px;
  border-top: 1px solid var(--line);
  font-size: 13px;
}
.method p:first-child {
  margin-bottom: 6px;
}
.method .muted {
  margin-top: 6px;
  font-size: 12px;
}
@media (max-width: 720px) {
  .method {
    padding: 12px 16px 0;
    margin-top: 8px;
  }
}
</style>
