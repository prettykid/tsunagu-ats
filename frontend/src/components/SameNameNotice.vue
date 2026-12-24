<script setup lang="ts">
import { ElAlert, ElButton, ElMessage, ElMessageBox } from 'element-plus'
import { ref } from 'vue'
import { mergeCandidate, type CandidateDetail, type SameName } from '../api/client'
import { currentLabel, yearMonth } from '../labels'

const props = defineProps<{ candidate: CandidateDetail }>()
const emit = defineEmits<{ merged: [candidate: CandidateDetail] }>()
const busy = ref(false)

const canMerge = (n: SameName) => n.current.status === 'pool' || n.current.status === 'none'

async function merge(n: SameName) {
  try {
    await ElMessageBox.confirm(
      '今回の応募を、登録済みの人の履歴に追加します。経歴は今回の職務経歴書の内容に置き換わり、以前の経歴に基づく判定は破棄されます。この操作は取り消せません。',
      '同じ人としてまとめますか？',
      { confirmButtonText: 'まとめる', cancelButtonText: 'キャンセル', type: 'warning' },
    )
  } catch {
    return
  }
  busy.value = true
  try {
    const saved = await mergeCandidate(props.candidate.id, n.candidateId)
    ElMessage.success('1人の応募履歴にまとめました。')
    emit('merged', saved)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <ElAlert type="warning" :closable="false" title="同じ氏名の応募者がいます">
    <p>同姓同名の可能性もあるため、同じ人かどうかを確認してください。別の人の場合は、このまま経歴を確定してください。</p>
    <ul>
      <li v-for="n in candidate.sameNames" :key="n.candidateId">
        <div>
          <RouterLink :to="`/candidates/${n.candidateId}`">{{ n.name }}</RouterLink>
          （現在：{{ currentLabel(n.current) }}）
          <p>
            前回：{{ n.lastJobTitle }}<template v-if="n.lastDecidedOn">・{{ yearMonth(n.lastDecidedOn) }}</template>
            　{{ n.lastReason }}
          </p>
        </div>
        <ElButton v-if="canMerge(n)" :loading="busy" @click="merge(n)">同じ人としてまとめる</ElButton>
        <span v-else>選考中または内定のため、まとめられません。</span>
      </li>
    </ul>
  </ElAlert>
</template>

<style scoped>
.el-alert {
  align-items: flex-start;
  margin-bottom: 20px;
  color: var(--text);
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
  padding-top: 12px;
}
</style>
