<script setup lang="ts">
import PageShell from '../components/PageShell.vue'
import SectionCard from '../components/SectionCard.vue'
import LoadError from '../components/LoadError.vue'
import PersonAvatar from '../components/PersonAvatar.vue'
import { useNotify } from '../notify'
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { getCandidate, getJob, matchCandidate, type Application, type CandidateDetail } from '../api/client'
import { aiMethod } from '../aiMethod'
import ApplicationCard from '../components/ApplicationCard.vue'
import ProfileForm from '../components/ProfileForm.vue'
import SameNameNotice from '../components/SameNameNotice.vue'
import { currentLabel, duration, isFinished, periodLabel } from '../labels'

const props = defineProps<{ id: number; from?: string; jobId?: number }>()
const candidate = ref<CandidateDetail>()
const error = ref('')
const editing = ref(false)
const matchingId = ref<number>()
const router = useRouter()
const notify = useNotify()
const back = ref({ to: '/applicants', label: '応募者一覧' })

async function load() {
  const id = props.id
  error.value = ''
  candidate.value = undefined
  editing.value = false
  try {
    const res = await getCandidate(id)
    if (id === props.id) candidate.value = res
  } catch (e) {
    if (id === props.id) error.value = (e as Error).message
  }
}

/** パンくずに、遷移元の画面を表示する。 */
async function loadBack() {
  const { from, jobId } = props
  if (from === 'pool') back.value = { to: '/talent-pool', label: 'タレントプール' }
  else if (from === 'excluded') back.value = { to: '/excluded', label: 'プール対象外' }
  else if (from === 'job' && jobId) {
    back.value = { to: `/jobs/${jobId}`, label: '求人' }
    const job = await getJob(jobId).catch(() => undefined)
    if (job && jobId === props.jobId) back.value = { to: `/jobs/${jobId}`, label: job.title }
  } else back.value = { to: '/applicants', label: '応募者一覧' }
}

/** 判定に失敗しても、確定した経歴は残る。担当者は「判定する」でやり直せる。 */
async function match(a: Application) {
  const { id } = props
  matchingId.value = a.id
  try {
    await matchCandidate(a.jobId, id, aiMethod.value)
    const res = await getCandidate(id)
    if (id === props.id) candidate.value = res
  } catch (e) {
    notify.error((e as Error).message)
  } finally {
    matchingId.value = undefined
  }
}

async function onSaved(saved: CandidateDetail) {
  candidate.value = saved
  editing.value = false
  notify.success('経歴の内容を確定しました。')
  const waiting = saved.applications.find((a) => !isFinished(a.status) && a.items.length === 0)
  if (waiting) await match(waiting)
}

async function onMerged(saved: CandidateDetail) {
  await router.replace(`/candidates/${saved.id}`)
}

watch(() => props.id, load, { immediate: true })
watch(() => [props.from, props.jobId], loadBack, { immediate: true })
</script>

<template>
  <PageShell :title="candidate?.name ?? '応募者'" :back="back">
    <template v-if="candidate" #badge>
      <UBadge :color="candidate.confirmed ? 'success' : 'warning'" variant="subtle">
        {{ candidate.confirmed ? '確認済み' : 'AI・未確認' }}
      </UBadge>
    </template>
    <LoadError v-if="error" :message="error" @retry="load" />
    <template v-if="candidate">
      <p class="flex items-center gap-3">
        <PersonAvatar :name="candidate.name" />
        <span>現在の状況：<strong>{{ currentLabel(candidate.current) }}</strong></span>
      </p>
      <SameNameNotice v-if="candidate.sameNames.length" :candidate="candidate" @merged="onMerged" />
      <div class="grid items-start gap-6 lg:grid-cols-2">
        <SectionCard title="経歴">
          <template #actions>
            <UButton v-if="candidate.confirmed && !editing" color="neutral" variant="outline" size="sm" icon="i-lucide-pencil" @click="editing = true">
              経歴を修正
            </UButton>
          </template>
          <template v-if="editing || !candidate.confirmed">
            <p v-if="!candidate.confirmed" class="mb-4 text-sm text-muted">
              AIが読み取った内容です。職務経歴書と見比べて、必要なら直してから確定してください。
            </p>
            <ProfileForm :key="candidate.id" :candidate="candidate" @saved="onSaved" @cancel="editing = false" />
          </template>
          <template v-else>
            <p v-if="candidate.summary" class="whitespace-pre-wrap">{{ candidate.summary }}</p>
            <dl class="my-3 grid grid-cols-[4.5rem_1fr] gap-y-1">
              <dt class="font-semibold">総経験</dt>
              <dd>{{ candidate.totalMonths ? duration(candidate.totalMonths) : '不明' }}</dd>
              <dt class="font-semibold">スキル</dt>
              <dd class="flex flex-wrap gap-1.5">
                <UBadge v-for="s in candidate.skills" :key="s" color="neutral" variant="subtle">{{ s }}</UBadge>
                <span v-if="!candidate.skills.length">記載なし</span>
              </dd>
            </dl>
            <p v-if="candidate.experiences.length === 0" class="text-muted">職務経歴の記載はありません。</p>
            <ol>
              <li v-for="(e, i) in candidate.experiences" :key="i" class="border-t border-default py-3.5">
                <p class="text-sm text-muted">{{ periodLabel(e.startYm, e.endYm) }}</p>
                <strong>{{ e.company }}</strong><template v-if="e.role">・{{ e.role }}</template>
                <p class="whitespace-pre-wrap">{{ e.description }}</p>
              </li>
            </ol>
          </template>
        </SectionCard>
        <div class="applications flex flex-col gap-4">
          <h2 class="font-semibold">応募の履歴（{{ candidate.applications.length }}件・新しい順）</h2>
          <ApplicationCard
            v-for="a in candidate.applications"
            :key="a.id"
            :application="a"
            :candidate="candidate"
            :matching="matchingId === a.id"
            @match="match(a)"
            @updated="candidate = $event"
          />
        </div>
      </div>
    </template>
  </PageShell>
</template>
