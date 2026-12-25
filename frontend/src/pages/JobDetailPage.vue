<script setup lang="ts">
import PageShell from '../components/PageShell.vue'
import SectionCard from '../components/SectionCard.vue'
import LoadError from '../components/LoadError.vue'
import PersonAvatar from '../components/PersonAvatar.vue'
import { confirm } from '../confirm'
import { useNotify } from '../notify'
import { computed, ref, watch } from 'vue'
import { getJob, setJobStatus, type JobDetail } from '../api/client'
import RequirementSimulator from '../components/RequirementSimulator.vue'
import { applicationStatusLabel, currentLabel, isFinished, jobStatusLabel, MAX_ACTIVE_PER_JOB, sourceLabel } from '../labels'

const props = defineProps<{ id: number }>()
const job = ref<JobDetail>()
const error = ref('')
const notify = useNotify()

const must = computed(() => job.value?.requirements.filter((r) => r.kind === 'must') ?? [])
const want = computed(() => job.value?.requirements.filter((r) => r.kind === 'want') ?? [])
/** 内定は選考中と分けて表示する。 */
const lists = computed(() => [
  { title: '選考中', people: job.value?.applicants.filter((a) => !isFinished(a.status) && a.status !== 'offer') ?? [] },
  { title: '内定', people: job.value?.applicants.filter((a) => a.status === 'offer') ?? [] },
])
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
  const ok = await confirm({
    title: closing ? '募集を終了しますか？' : '募集を再開しますか？',
    message: closing
      ? '新しい応募者を選考に追加できなくなります。選考中の応募者の選考は続けられます。'
      : '応募者を選考に追加できるようになります。',
    confirmLabel: closing ? '終了する' : '再開する',
  })
  if (!ok) return
  try {
    job.value = await setJobStatus(current.id, closing ? 'closed' : 'open')
    notify.success(closing ? '募集を終了しました。' : '募集を再開しました。')
  } catch (e) {
    notify.error((e as Error).message)
  }
}

watch(() => props.id, load, { immediate: true })
</script>

<template>
  <PageShell :title="job?.title ?? '求人'" :back="{ to: '/jobs', label: '求人一覧' }">
    <template v-if="job" #badge>
      <UBadge :color="job.status === 'open' ? 'success' : 'neutral'" variant="subtle">{{ jobStatusLabel[job.status] }}</UBadge>
    </template>
    <template v-if="job" #actions>
      <UButton color="neutral" variant="outline" :icon="job.status === 'open' ? 'i-lucide-lock' : 'i-lucide-lock-open'" @click="toggleStatus(job)">
        {{ job.status === 'open' ? '募集を終了' : '募集を再開' }}
      </UButton>
    </template>
    <LoadError v-if="error" :message="error" @retry="load" />
    <template v-if="job">
      <UCard>
        <p v-if="job.description" class="mb-3 whitespace-pre-wrap">{{ job.description }}</p>
        <dl class="grid grid-cols-[3.5rem_1fr] gap-y-2 text-sm">
          <dt class="font-semibold">必須</dt>
          <dd class="flex flex-wrap gap-2">
            <UBadge v-for="r in must" :key="r.id" variant="subtle" size="lg">{{ r.text }}</UBadge>
          </dd>
          <template v-if="want.length">
            <dt class="font-semibold">歓迎</dt>
            <dd class="flex flex-wrap gap-2">
              <UBadge v-for="r in want" :key="r.id" color="neutral" variant="subtle" size="lg">{{ r.text }}</UBadge>
            </dd>
          </template>
        </dl>
      </UCard>
      <RequirementSimulator :job="job" @updated="job = $event" />
      <section class="applicants">
        <h2 class="text-lg font-semibold">この求人の応募者<span class="font-normal text-muted">（{{ job.applicants.length }}名）</span></h2>
        <p class="mb-3 text-sm text-muted">選考中は{{ job.activeCount }}名です。同時に選考できるのは{{ MAX_ACTIVE_PER_JOB }}名までです。</p>
        <div class="grid items-start gap-4 lg:grid-cols-3">
          <SectionCard v-for="l in lists" :key="l.title" :title="l.title" :count="`${l.people.length}名`" flush>
            <p v-if="l.people.length === 0" class="px-5 py-4 text-sm text-muted">該当者はいません。</p>
            <ul class="rows">
              <li v-for="a in l.people" :key="a.candidateId" class="flex items-center gap-3">
                <PersonAvatar :name="a.name" />
                <div class="min-w-0">
                  <RouterLink :to="`/candidates/${a.candidateId}?from=job&jobId=${job.id}`" class="link">{{ a.name }}</RouterLink>
                  <p class="text-sm text-muted">{{ sourceLabel[a.source] }}・{{ applicationStatusLabel[a.status] }}</p>
                  <p class="text-sm text-muted">
                    <template v-if="a.mustMet !== null">必須{{ must.length }}件中 {{ a.mustMet }}件を充足</template>
                    <template v-else>判定待ち</template>
                  </p>
                </div>
              </li>
            </ul>
          </SectionCard>
          <SectionCard title="選考終了" :count="`${finished.length}名`" flush>
            <p v-if="finished.length === 0" class="px-5 py-4 text-sm text-muted">該当者はいません。</p>
            <ul class="rows max-h-96 overflow-y-auto">
              <li v-for="a in finished" :key="a.candidateId" class="flex items-center gap-3">
                <PersonAvatar :name="a.name" />
                <div class="min-w-0">
                  <RouterLink :to="`/candidates/${a.candidateId}?from=job&jobId=${job.id}`" class="link">{{ a.name }}</RouterLink>
                  <p class="text-sm text-muted">現在：{{ currentLabel(a.current) }}</p>
                </div>
              </li>
            </ul>
          </SectionCard>
        </div>
      </section>
    </template>
  </PageShell>
</template>
