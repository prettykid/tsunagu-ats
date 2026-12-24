<script setup lang="ts">
import { ElRadio, ElRadioGroup } from 'element-plus'
import { onMounted } from 'vue'
import { aiInfo, aiMethod, loadAiInfo, methodLabel } from '../aiMethod'

onMounted(() => loadAiInfo().catch(() => undefined))
</script>

<template>
  <div v-if="aiInfo" class="method">
    <p id="method-label">読み取り・判定の方法</p>
    <ElRadioGroup v-model="aiMethod" size="small" aria-labelledby="method-label">
      <ElRadio value="keyword">{{ methodLabel.keyword }}</ElRadio>
      <ElRadio value="recorded" :disabled="!aiInfo.recorded">{{ methodLabel.recorded }}</ElRadio>
      <ElRadio value="ai" :disabled="!aiInfo.available">{{ methodLabel.ai }}</ElRadio>
    </ElRadioGroup>
    <p class="muted">
      <template v-if="aiMethod === 'keyword'">AIを使わない簡易な判定です。</template>
      <template v-else-if="aiMethod === 'recorded'">以前に{{ aiInfo.recordedModel.replace('recorded:', '') }}が返した結果を使います。</template>
      <template v-else>{{ aiInfo.model }}を呼び出します。</template>
    </p>
    <p v-if="!aiInfo.available" class="muted">APIキーがないため、AIは選べません。</p>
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
.method :deep(.el-radio-group) {
  display: grid;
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
