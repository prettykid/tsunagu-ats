<script setup lang="ts">
import { ElButton, ElMessage, ElMessageBox, ElTag } from 'element-plus'
import { computed, ref, watch } from 'vue'
import { getJob, setJobStatus, type JobDetail } from '../api/client'
import RequirementSimulator from '../components/RequirementSimulator.vue'
import { applicationStatusLabel, currentLabel, isFinished, jobStatusLabel, MAX_ACTIVE_PER_JOB, sourceLabel } from '../labels'

const props = defineProps<{ id: number }>()
const job = ref<JobDetail>()
const error = ref('')

const must = computed(() => job.value?.requirements.filter((r) => r.kind === 'must') ?? [])
const want = computed(() => job.value?.requirements.filter((r) => r.kind === 'want') ?? [])
const ongoing = computed(() => job.value?.applicants.filter((a) => !isFinished(a.status)) ?? [])
const finished = computed(() => job.value?.applicants.filter((a) => isFinished(a.status)) ?? [])

async function load() {
  const id = props.id
  error.value = ''
  job.value = undefined
  try {
    const res = await getJob(id)
    if (id === props.id) job.value = res
  } catch (e) {
    if (id === props.id) error.value = (e as Error).message
  }
}

async function toggleStatus(current: JobDetail) {
  const closing = current.status === 'open'
  try {
    await ElMessageBox.confirm(
      closing
        ? '新しい応募者を選考に追加できなくなります。選考中の応募者の選考は続けられます。'
        : '応募者を選考に追加できるようになります。',
      closing ? '募集を終了しますか？' : '募集を再開しますか？',
      { confirmButtonText: closing ? '終了する' : '再開する', cancelButtonText: 'キャンセル' },
    )
  } catch {
    return
  }
  try {
    job.value = await setJobStatus(current.id, closing ? 'closed' : 'open')
    ElMessage.success(closing ? '募集を終了しました。' : '募集を再開しました。')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

watch(() => props.id, load, { immediate: true })
</script>

<template>
  <nav class="breadcrumb" aria-label="パンくず">
    <RouterLink to="/jobs">求人一覧</RouterLink><template v-if="job"> › {{ job.title }}</template>
  </nav>
  <p v-if="error" class="card error" role="alert">{{ error }}</p>
  <template v-if="job">
    <header>
      <h1>{{ job.title }}</h1>
      <ElButton @click="toggleStatus(job)">{{ job.status === 'open' ? '募集を終了' : '募集を再開' }}</ElButton>
    </header>
    <section class="card">
      <p class="muted">{{ jobStatusLabel[job.status] }}</p>
      <p v-if="job.description" class="description">{{ job.description }}</p>
      <dl>
        <dt>必須</dt>
        <dd v-for="r in must" :key="r.id">{{ r.text }}</dd>
        <template v-if="want.length">
          <dt>歓迎</dt>
          <dd v-for="r in want" :key="r.id">{{ r.text }}</dd>
        </template>
      </dl>
    </section>
    <RequirementSimulator class="card" :job="job" @updated="job = $event" />
    <section class="card">
      <h2>この求人の応募者（{{ job.applicants.length }}名）</h2>
      <p class="muted">選考中は{{ job.activeCount }}名です。同時に選考できるのは{{ MAX_ACTIVE_PER_JOB }}名までです。</p>
      <p v-if="job.applicants.length === 0" class="muted">応募者はまだいません。</p>
      <template v-if="ongoing.length">
        <h3>選考中・内定（{{ ongoing.length }}名）</h3>
        <ul>
          <li v-for="a in ongoing" :key="a.candidateId">
            <div>
              <RouterLink :to="`/candidates/${a.candidateId}?from=job&jobId=${job.id}`">{{ a.name }}</RouterLink>
              <p class="muted">{{ sourceLabel[a.source] }}・{{ applicationStatusLabel[a.status] }}</p>
            </div>
            <ElTag v-if="a.mustMet !== null" effect="plain">必須{{ must.length }}件中 {{ a.mustMet }}件を充足</ElTag>
            <ElTag v-else type="info" effect="plain">判定待ち</ElTag>
          </li>
        </ul>
      </template>
      <template v-if="finished.length">
        <h3>選考終了（{{ finished.length }}名）</h3>
        <ul>
          <li v-for="a in finished" :key="a.candidateId">
            <RouterLink :to="`/candidates/${a.candidateId}?from=job&jobId=${job.id}`">{{ a.name }}</RouterLink>
            <span class="muted">現在：{{ currentLabel(a.current) }}</span>
          </li>
        </ul>
      </template>
    </section>
  </template>
</template>

<style scoped>
header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 8px 16px;
  margin-bottom: 16px;
}
header h1 {
  margin: 0;
}
.card + .card {
  margin-top: 20px;
}
.description {
  white-space: pre-wrap;
}
dl {
  display: grid;
  grid-template-columns: 56px 1fr;
  margin: 12px 0 0;
}
dt {
  grid-column: 1;
  font-weight: 700;
}
dd {
  grid-column: 2;
  margin: 0;
}
h3 {
  margin: 16px 0 0;
  font-size: 15px;
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 0;
  border-bottom: 1px solid var(--line);
}
li:last-child {
  border-bottom: 0;
}
li a {
  font-weight: 700;
}
li p {
  font-size: 14px;
}
</style>
