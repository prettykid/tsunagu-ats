<script setup lang="ts">
import { ElButton, ElMessage } from 'element-plus'
import { computed, onMounted, ref } from 'vue'
import { listJobs, type Job } from '../api/client'
import JobForm from '../components/JobForm.vue'
import { jobStatusLabel } from '../labels'

const jobs = ref<Job[]>()
const limit = ref(0)
const error = ref('')
const openCount = computed(() => jobs.value?.filter((j) => j.status === 'open').length ?? 0)
const full = computed(() => jobs.value !== undefined && openCount.value >= limit.value)

async function load() {
  error.value = ''
  try {
    const res = await listJobs()
    jobs.value = res.jobs
    limit.value = res.limit
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function onCreated() {
  ElMessage.success('求人を登録しました。')
  await load()
}

onMounted(load)
</script>

<template>
  <h1>求人</h1>
  <p v-if="error" class="card error" role="alert">
    {{ error }} <ElButton size="small" @click="load">再読み込み</ElButton>
  </p>
  <div v-if="jobs" class="columns">
    <section class="card">
      <h2>求人一覧（{{ jobs.length }}件）</h2>
      <p class="muted">募集中は{{ openCount }}件です。同時に募集できるのは{{ limit }}件までです。</p>
      <p v-if="jobs.length === 0" class="muted">求人はまだありません。</p>
      <ul>
        <li v-for="job in jobs" :key="job.id">
          <RouterLink :to="`/jobs/${job.id}`">{{ job.title }}</RouterLink>
          <p class="muted">
            {{ jobStatusLabel[job.status] }}・選考中の応募者 {{ job.activeCount }}名
          </p>
        </li>
      </ul>
    </section>
    <section class="card">
      <h2>新しい求人を登録</h2>
      <p v-if="full" class="muted">募集中の求人が上限に達しています。登録するには、求人の詳細で募集を終了してください。</p>
      <JobForm :disabled="full" @saved="onCreated" />
    </section>
  </div>
</template>

<style scoped>
.columns {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(360px, 100%), 1fr));
  gap: 24px;
  align-items: start;
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  padding: 14px 0;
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
