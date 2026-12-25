<script setup lang="ts">
import { confirm } from '../confirm'
import { useNotify } from '../notify'
import { ref } from 'vue'
import { mergeCandidate, type CandidateDetail, type SameName } from '../api/client'
import { currentLabel, yearMonth } from '../labels'

const props = defineProps<{ candidate: CandidateDetail }>()
const emit = defineEmits<{ merged: [candidate: CandidateDetail] }>()
const busy = ref(false)
const notify = useNotify()

const canMerge = (n: SameName) => n.current.status === 'pool' || n.current.status === 'none'

async function merge(n: SameName) {
  const ok = await confirm({
    title: '同じ人としてまとめますか？',
    message: '今回の応募を、登録済みの人の履歴に追加します。経歴は今回の職務経歴書の内容に置き換わり、以前の経歴に基づく判定は破棄されます。この操作は取り消せません。',
    confirmLabel: 'まとめる',
  })
  if (!ok) return
  busy.value = true
  try {
    const saved = await mergeCandidate(props.candidate.id, n.candidateId)
    notify.success('1人の応募履歴にまとめました。')
    emit('merged', saved)
  } catch (e) {
    notify.error((e as Error).message)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <UAlert color="warning" variant="subtle" :ui="{ title: 'text-amber-800', description: 'text-amber-800' }" icon="i-lucide-triangle-alert" title="同じ氏名の応募者がいます">
    <template #description>
      <p>同姓同名の可能性もあるため、同じ人かどうかを確認してください。別の人の場合は、このまま経歴を確定してください。</p>
      <ul>
        <li v-for="n in candidate.sameNames" :key="n.candidateId" class="flex flex-wrap items-center justify-between gap-3 pt-3 text-default">
          <div>
            <RouterLink :to="`/candidates/${n.candidateId}`" class="link">{{ n.name }}</RouterLink>
            （現在：{{ currentLabel(n.current) }}）
            <p class="text-muted">
              前回：{{ n.lastJobTitle }}<template v-if="n.lastDecidedOn">・{{ yearMonth(n.lastDecidedOn) }}</template>
              　{{ n.lastReason }}
            </p>
          </div>
          <UButton v-if="canMerge(n)" color="neutral" variant="outline" icon="i-lucide-git-merge" :loading="busy" @click="merge(n)">
            同じ人としてまとめる
          </UButton>
          <span v-else>選考中または内定のため、まとめられません。</span>
        </li>
      </ul>
    </template>
  </UAlert>
</template>
