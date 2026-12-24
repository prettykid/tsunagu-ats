<script setup lang="ts">
import { ElButton, ElTag } from 'element-plus'
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { getJob, type Job, type JobDetail } from '../api/client'
import JobEditDialog from '../components/JobEditDialog.vue'
import RequirementSimulator from '../components/RequirementSimulator.vue'
import { confirmDeleteJob } from '../composables/useDeleteJob'
import { applicationStatusLabel, jobStatusLabel, MAX_ACTIVE_PER_JOB, sourceLabel } from '../labels'

const props = defineProps<{ id: number }>()
const router = useRouter()
const job = ref<JobDetail>()
const error = ref('')
const editing = ref<Job>()

const must = computed(() => job.value?.requirements.filter((r) => r.kind === 'must') ?? [])
const want = computed(() => job.value?.requirements.filter((r) => r.kind === 'want') ?? [])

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

async function remove() {
  if (job.value && (await confirmDeleteJob(job.value))) await router.push('/jobs')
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
      <div>
        <ElButton @click="editing = job">求人を編集</ElButton>
        <ElButton type="danger" plain @click="remove">削除</ElButton>
      </div>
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
      <h2>この求人の応募者（選考中 {{ job.activeCount }}/{{ MAX_ACTIVE_PER_JOB }}名）</h2>
      <p v-if="job.applicants.length === 0" class="muted">応募者はまだいません。</p>
      <ul>
        <li v-for="a in job.applicants" :key="a.candidateId">
          <div>
            <strong>{{ a.name }}</strong>
            <p class="muted">{{ sourceLabel[a.source] }}・{{ applicationStatusLabel[a.status] }}</p>
          </div>
          <ElTag v-if="a.mustMet !== null" effect="plain">必須 {{ a.mustMet }}/{{ must.length }}</ElTag>
          <ElTag v-else type="info" effect="plain">未照合</ElTag>
        </li>
      </ul>
    </section>
  </template>
  <JobEditDialog v-model="editing" @saved="job = $event" />
</template>

<style scoped>
.breadcrumb {
  margin-bottom: 16px;
  font-size: 14px;
}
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
li p {
  font-size: 14px;
}
</style>
