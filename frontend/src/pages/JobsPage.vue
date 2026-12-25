<script setup lang="ts">
import PageShell from '../components/PageShell.vue'
import SectionCard from '../components/SectionCard.vue'
import LoadError from '../components/LoadError.vue'
import { useNotify } from '../notify'
import { computed, onMounted, ref } from 'vue'
import { listJobs, type Job } from '../api/client'
import JobForm from '../components/JobForm.vue'
import { jobStatusLabel } from '../labels'

const jobs = ref<Job[]>()
const limit = ref(0)
const error = ref('')
const notify = useNotify()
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
  notify.success('求人を登録しました。')
  await load()
}

onMounted(load)
</script>

<template>
  <PageShell title="求人一覧">
    <LoadError v-if="error" :message="error" @retry="load" />
    <div v-if="jobs" class="grid items-start gap-6 lg:grid-cols-2">
      <SectionCard
        title="求人一覧"
        :count="`${jobs.length}件`"
        :note="`募集中は${openCount}件です。同時に募集できるのは${limit}件までです。`"
        flush
      >
        <p v-if="jobs.length === 0" class="px-5 py-4 text-sm text-muted">求人はまだありません。</p>
        <ul class="rows">
          <li v-for="job in jobs" :key="job.id" class="flex items-center justify-between gap-3">
            <div>
              <RouterLink :to="`/jobs/${job.id}`" class="link">{{ job.title }}</RouterLink>
              <p class="text-sm text-muted">選考中の応募者 {{ job.activeCount }}名</p>
            </div>
            <UBadge :color="job.status === 'open' ? 'success' : 'neutral'" variant="subtle">
              {{ jobStatusLabel[job.status] }}
            </UBadge>
          </li>
        </ul>
      </SectionCard>
      <SectionCard title="新しい求人を登録">
        <p v-if="full" class="mb-4 text-sm text-muted">募集中の求人が上限に達しています。登録するには、求人の詳細で募集を終了してください。</p>
        <JobForm :disabled="full" @saved="onCreated" />
      </SectionCard>
    </div>
  </PageShell>
</template>
