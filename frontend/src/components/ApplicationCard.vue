<script setup lang="ts">
import { confirm } from '../confirm'
import { useNotify } from '../notify'
import { computed, ref } from 'vue'
import { changeStatus, type Application, type ApplicationStatus, type CandidateDetail } from '../api/client'
import { aiMethod, methodLabel, methodOf, modelLabel } from '../aiMethod'
import { applicationStatusLabel, isFinished, periodLabel, sourceLabel, yearMonth } from '../labels'
import EvidenceList from './EvidenceList.vue'

const props = defineProps<{ application: Application; candidate: CandidateDetail; matching: boolean }>()
const emit = defineEmits<{ updated: [candidate: CandidateDetail]; match: [] }>()

const next: Partial<Record<ApplicationStatus, ApplicationStatus>> = {
  screening: 'first_interview',
  first_interview: 'final_interview',
  final_interview: 'offer',
}
const nextStatus = computed(() => next[props.application.status])
const finished = computed(() => isFinished(props.application.status))

const confirmed = computed(() => props.candidate.confirmed)
/** 年数の要件を確認しやすいよう、根拠が書かれている経歴の期間を添える。 */
const items = computed(() => {
  const compact = (s: string) => s.replace(/\s/g, '')
  return props.application.items.map((i) => {
    const e = i.evidence
      ? props.candidate.experiences.find((x) => compact(x.description).includes(compact(i.evidence)))
      : undefined
    return { ...i, period: e && periodLabel(e.startYm, e.endYm) }
  })
})

/** 判定がないか、選択中と違う方法で判定した場合に、判定できる。 */
const matchLabel = computed(() => {
  if (finished.value || !confirmed.value || props.matching) return ''
  if (items.value.length === 0) return '判定する'
  return methodOf(props.application.model) === aiMethod.value ? '' : `${methodLabel[aiMethod.value]}で判定し直す`
})

const busy = ref(false)
const notify = useNotify()
const rejecting = ref<'pooled' | 'rejected'>()
const reason = ref('')
const error = ref('')

async function save(status: ApplicationStatus, text = '') {
  busy.value = true
  try {
    const saved = await changeStatus(props.application.id, status, text)
    rejecting.value = undefined
    notify.success(`選考状況を「${applicationStatusLabel[status]}」に変更しました。`)
    emit('updated', saved)
  } catch (e) {
    if (rejecting.value) error.value = (e as Error).message
    else notify.error((e as Error).message)
  } finally {
    busy.value = false
  }
}

async function advance(status: ApplicationStatus) {
  const ok = await confirm({
    title: `「${applicationStatusLabel[status]}」に進めますか？`,
    message: '前の選考状況には戻せません。',
    confirmLabel: '進める',
  })
  if (!ok) return
  await save(status)
}

function openReject(status: 'pooled' | 'rejected') {
  reason.value = ''
  error.value = ''
  rejecting.value = status
}
</script>

<template>
  <UCard class="application">
    <header class="flex items-center justify-between gap-4">
      <h3 class="font-semibold">
        <RouterLink :to="`/jobs/${application.jobId}`" class="link">{{ application.jobTitle }}</RouterLink>
      </h3>
      <UBadge :color="finished ? 'neutral' : application.status === 'offer' ? 'success' : 'primary'" variant="subtle">
        {{ applicationStatusLabel[application.status] }}
      </UBadge>
    </header>
    <p class="text-sm text-muted">
      応募経路：{{ sourceLabel[application.source] }}
      <template v-if="application.decidedOn">・決定：{{ yearMonth(application.decidedOn) }}</template>
    </p>
    <p v-if="application.reason" class="whitespace-pre-wrap">理由：{{ application.reason }}</p>

    <h4 class="mt-4 mb-1 text-sm font-semibold">この求人の要件に対する判定</h4>
    <p v-if="matching" class="text-sm text-muted" role="status">判定しています…</p>
    <template v-else-if="items.length">
      <EvidenceList :items="items" />
      <p class="text-sm text-muted">判定方法：{{ modelLabel(application.model) }}</p>
    </template>
    <p v-else class="text-sm text-muted">{{ finished ? 'この応募には判定の記録がありません。' : 'まだ判定していません。' }}</p>
    <UButton v-if="matchLabel" class="mt-2" variant="subtle" icon="i-lucide-refresh-cw" :disabled="busy" @click="emit('match')">
      {{ matchLabel }}
    </UButton>

    <template v-if="!finished">
      <div class="mt-4 mb-2 flex flex-wrap gap-2">
        <UButton v-if="nextStatus" :disabled="!confirmed || busy || matching" @click="advance(nextStatus)">
          {{ applicationStatusLabel[nextStatus] }}に進める
        </UButton>
        <UButton color="neutral" variant="outline" :disabled="!confirmed || busy || matching" @click="openReject('pooled')">
          不採用（プールに残す）
        </UButton>
        <UButton color="error" variant="soft" :disabled="!confirmed || busy || matching" @click="openReject('rejected')">
          不採用（プールに残さない）
        </UButton>
      </div>
      <p class="text-sm text-muted">
        {{ confirmed ? '判定は参考情報です。合否は担当者が判断します。' : '経歴の内容を確定すると、選考を進められます。' }}
      </p>
    </template>

    <UModal
      :open="rejecting !== undefined"
      :title="rejecting === 'pooled' ? '不採用（プールに残す）' : '不採用（プールに残さない）'"
      :description="
        rejecting === 'pooled'
          ? 'ほかの求人で選考中でなければ、今後の求人要件の試算対象になります。'
          : '「プール対象外」に移り、今後の求人要件の試算対象から外れます。以前の応募でプールに残していた場合も外れます。'
      "
      @update:open="rejecting = undefined"
    >
      <template #body>
        <form class="flex flex-col gap-4" @submit.prevent="rejecting && save(rejecting, reason)">
          <UFormField label="理由" required>
            <UTextarea v-model="reason" :rows="3" :maxlength="500" class="w-full" />
          </UFormField>
          <UAlert v-if="error" color="error" variant="subtle" :title="error" />
          <div class="flex gap-2">
            <UButton type="submit" :loading="busy" :disabled="!reason.trim()">決定する</UButton>
            <UButton color="neutral" variant="outline" :disabled="busy" @click="rejecting = undefined">キャンセル</UButton>
          </div>
        </form>
      </template>
    </UModal>
  </UCard>
</template>
