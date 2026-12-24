<script setup lang="ts">
import { ElButton, ElMessage, ElTag } from 'element-plus'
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
    ElMessage.error((e as Error).message)
  } finally {
    matchingId.value = undefined
  }
}

async function onSaved(saved: CandidateDetail) {
  candidate.value = saved
  editing.value = false
  ElMessage.success('経歴の内容を確定しました。')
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
  <nav class="breadcrumb" aria-label="パンくず">
    <RouterLink :to="back.to">{{ back.label }}</RouterLink><template v-if="candidate"> › {{ candidate.name }}</template>
  </nav>
  <p v-if="error" class="card error" role="alert">
    {{ error }} <ElButton size="small" @click="load">再読み込み</ElButton>
  </p>
  <template v-if="candidate">
    <h1>
      {{ candidate.name }}
      <ElTag :type="candidate.confirmed ? 'success' : 'warning'">
        {{ candidate.confirmed ? '確認済み' : 'AI・未確認' }}
      </ElTag>
    </h1>
    <p class="current">現在の状況：<strong>{{ currentLabel(candidate.current) }}</strong></p>
    <SameNameNotice v-if="candidate.sameNames.length" :candidate="candidate" @merged="onMerged" />
    <div class="columns">
      <section class="card">
        <header>
          <h2>経歴</h2>
          <ElButton v-if="candidate.confirmed && !editing" @click="editing = true">経歴を修正</ElButton>
        </header>
        <template v-if="editing || !candidate.confirmed">
          <p v-if="!candidate.confirmed" class="muted intro">
            AIが読み取った内容です。職務経歴書と見比べて、必要なら直してから確定してください。
          </p>
          <ProfileForm :key="candidate.id" :candidate="candidate" @saved="onSaved" @cancel="editing = false" />
        </template>
        <template v-else>
          <p v-if="candidate.summary" class="text">{{ candidate.summary }}</p>
          <dl>
            <dt>総経験</dt>
            <dd>{{ candidate.totalMonths ? duration(candidate.totalMonths) : '不明' }}</dd>
            <dt>スキル</dt>
            <dd>{{ candidate.skills.join('、') || '記載なし' }}</dd>
          </dl>
          <p v-if="candidate.experiences.length === 0" class="muted">職務経歴の記載はありません。</p>
          <ol>
            <li v-for="(e, i) in candidate.experiences" :key="i">
              <p class="muted period">
                {{ periodLabel(e.startYm, e.endYm) }}
              </p>
              <strong>{{ e.company }}</strong><template v-if="e.role">・{{ e.role }}</template>
              <p class="text">{{ e.description }}</p>
            </li>
          </ol>
        </template>
      </section>
      <div class="applications">
        <h2>応募の履歴（{{ candidate.applications.length }}件・新しい順）</h2>
        <ApplicationCard
          v-for="a in candidate.applications"
          :key="a.id"
          class="card"
          :application="a"
          :candidate="candidate"
          :matching="matchingId === a.id"
          @match="match(a)"
          @updated="candidate = $event"
        />
      </div>
    </div>
  </template>
</template>

<style scoped>
h1 .el-tag {
  margin-left: 8px;
  vertical-align: middle;
}
h1 {
  margin-bottom: 4px;
}
.current {
  margin-bottom: 20px;
}
.applications h2 {
  margin: 0;
}
.columns {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(400px, 100%), 1fr));
  gap: 24px;
  align-items: start;
}
.applications {
  display: grid;
  gap: 20px;
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
header h2 {
  margin: 0;
}
.intro {
  margin-bottom: 16px;
}
.text {
  white-space: pre-wrap;
}
dl {
  display: grid;
  grid-template-columns: 72px 1fr;
  margin: 12px 0;
}
dt {
  font-weight: 700;
}
dd {
  margin: 0;
}
ol {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  padding: 14px 0;
  border-top: 1px solid var(--line);
}
.period {
  font-size: 14px;
}
</style>
