<script setup lang="ts">
import { ElAlert, ElButton, ElDialog, ElForm, ElFormItem, ElInput, ElMessage, ElMessageBox, ElTag } from 'element-plus'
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
const rejecting = ref<'pooled' | 'rejected'>()
const reason = ref('')
const error = ref('')

async function save(status: ApplicationStatus, text = '') {
  busy.value = true
  try {
    const saved = await changeStatus(props.application.id, status, text)
    rejecting.value = undefined
    ElMessage.success(`選考状況を「${applicationStatusLabel[status]}」に変更しました。`)
    emit('updated', saved)
  } catch (e) {
    if (rejecting.value) error.value = (e as Error).message
    else ElMessage.error((e as Error).message)
  } finally {
    busy.value = false
  }
}

async function advance(status: ApplicationStatus) {
  try {
    await ElMessageBox.confirm(
      '前の選考状況には戻せません。',
      `「${applicationStatusLabel[status]}」に進めますか？`,
      { confirmButtonText: '進める', cancelButtonText: 'キャンセル' },
    )
  } catch {
    return
  }
  await save(status)
}

function openReject(status: 'pooled' | 'rejected') {
  reason.value = ''
  error.value = ''
  rejecting.value = status
}
</script>

<template>
  <section>
    <header>
      <h2>
        <RouterLink :to="`/jobs/${application.jobId}`">{{ application.jobTitle }}</RouterLink>
      </h2>
      <ElTag :type="finished ? 'info' : 'primary'">{{ applicationStatusLabel[application.status] }}</ElTag>
    </header>
    <p class="muted meta">
      応募経路：{{ sourceLabel[application.source] }}
      <template v-if="application.decidedOn">・決定：{{ yearMonth(application.decidedOn) }}</template>
    </p>
    <p v-if="application.reason" class="reason">理由：{{ application.reason }}</p>

    <h3>この求人の要件に対する判定</h3>
    <p v-if="matching" class="muted" role="status">判定しています…</p>
    <template v-else-if="items.length">
      <EvidenceList :items="items" />
      <p class="muted meta">判定方法：{{ modelLabel(application.model) }}</p>
    </template>
    <p v-else class="muted">{{ finished ? 'この応募には判定の記録がありません。' : 'まだ判定していません。' }}</p>
    <ElButton v-if="matchLabel" class="match" :disabled="busy" @click="emit('match')">{{ matchLabel }}</ElButton>

    <template v-if="!finished">
      <div class="actions">
        <ElButton v-if="nextStatus" type="primary" :disabled="!confirmed || busy || matching" @click="advance(nextStatus)">
          {{ applicationStatusLabel[nextStatus] }}に進める
        </ElButton>
        <ElButton :disabled="!confirmed || busy || matching" @click="openReject('pooled')">不採用（プールに残す）</ElButton>
        <ElButton type="danger" plain :disabled="!confirmed || busy || matching" @click="openReject('rejected')">
          不採用（プールに残さない）
        </ElButton>
      </div>
      <p class="muted meta">
        {{ confirmed ? '判定は参考情報です。合否は担当者が判断します。' : '経歴の内容を確定すると、選考を進められます。' }}
      </p>
    </template>

    <ElDialog
      :model-value="rejecting !== undefined"
      :title="rejecting === 'pooled' ? '不採用（プールに残す）' : '不採用（プールに残さない）'"
      width="min(520px, 92vw)"
      @update:model-value="rejecting = undefined"
    >
      <p class="note">
        {{
          rejecting === 'pooled'
            ? 'ほかの求人で選考中でなければ、今後の求人要件の試算対象になります。'
            : '「プール対象外」に移り、今後の求人要件の試算対象から外れます。以前の応募でプールに残していた場合も外れます。'
        }}
      </p>
      <ElForm label-position="top" @submit.prevent="rejecting && save(rejecting, reason)">
        <ElFormItem label="理由" required>
          <ElInput v-model="reason" type="textarea" :rows="3" maxlength="500" />
        </ElFormItem>
        <ElAlert v-if="error" class="note" type="error" :closable="false" :title="error" />
        <ElButton type="primary" native-type="submit" :loading="busy" :disabled="!reason.trim()">決定する</ElButton>
        <ElButton :disabled="busy" @click="rejecting = undefined">キャンセル</ElButton>
      </ElForm>
    </ElDialog>
  </section>
</template>

<style scoped>
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
h2 {
  margin: 0;
}
h3 {
  margin: 16px 0 4px;
  font-size: 15px;
}
.meta {
  font-size: 14px;
}
.reason {
  white-space: pre-wrap;
}
.match {
  margin-top: 8px;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 16px 0 8px;
}
.actions :deep(.el-button) {
  margin-left: 0;
}
.note {
  margin-bottom: 16px;
}
</style>
