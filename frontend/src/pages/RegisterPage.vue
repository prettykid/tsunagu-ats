<script setup lang="ts">
import PageShell from '../components/PageShell.vue'
import LoadError from '../components/LoadError.vue'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  listJobs,
  registerCandidate,
  type ApplicationSource,
  type Job,
} from '../api/client'
import { aiInfo as ai, aiMethod, loadAiInfo } from '../aiMethod'
import { MAX_ACTIVE_PER_JOB, sourceLabel } from '../labels'

const sources: ApplicationSource[] = ['media', 'agent', 'referral']

const router = useRouter()
const jobs = ref<Job[]>()
const jobId = ref<number>()
const source = ref<ApplicationSource>('media')
const sample = ref<string>()
const error = ref('')
const loadError = ref('')
const saving = ref(false)
const openJobs = computed(() => jobs.value?.filter((j) => j.status === 'open') ?? [])
const isFull = (j: Job) => j.activeCount >= MAX_ACTIVE_PER_JOB
const jobOptions = computed(() =>
  openJobs.value.map((j) => ({
    value: j.id,
    label: isFull(j) ? `${j.title}（選考中が上限の${MAX_ACTIVE_PER_JOB}名）` : j.title,
    disabled: isFull(j),
  })),
)
const sourceOptions = sources.map((s) => ({ value: s, label: sourceLabel[s] }))
const sampleOptions = computed(() => ai.value?.samples.map((s) => ({ value: s.file, label: s.label, note: s.note })) ?? [])

async function load() {
  loadError.value = ''
  try {
    const [list] = await Promise.all([listJobs(), loadAiInfo()])
    jobs.value = list.jobs
    jobId.value = openJobs.value.find((j) => !isFull(j))?.id
  } catch (e) {
    loadError.value = (e as Error).message
  }
}

async function submit() {
  if (!jobId.value || !sample.value) return
  error.value = ''
  saving.value = true
  try {
    const saved = await registerCandidate(jobId.value, source.value, sample.value, aiMethod.value)
    await router.push(`/candidates/${saved.id}`)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <PageShell title="応募者を登録" :back="{ to: '/applicants', label: '応募者一覧' }">
    <LoadError v-if="loadError" :message="loadError" @retry="load" />
    <UCard v-if="ai && jobs" class="max-w-2xl">
      <form class="flex flex-col gap-5" @submit.prevent="submit">
        <p v-if="openJobs.length === 0" class="text-sm text-muted">募集中の求人がありません。</p>
        <URadioGroup v-model="jobId" class="jobs" legend="応募先の求人" :items="jobOptions" :disabled="saving" required />
        <URadioGroup v-model="source" legend="応募経路" :items="sourceOptions" orientation="horizontal" :disabled="saving" required />
        <div>
          <URadioGroup v-model="sample" class="samples" legend="職務経歴書（架空のサンプル）" :items="sampleOptions" :disabled="saving" variant="card" required>
            <template #description="{ item }">
              <span class="block">{{ item.note }}</span>
              <a :href="`/api/samples/${item.value}`" target="_blank" rel="noopener" class="link text-sm" @click.stop>PDFを見る</a>
            </template>
          </URadioGroup>
        </div>
        <UAlert v-if="error" color="error" variant="subtle" :title="error" />
        <UButton type="submit" class="self-start" icon="i-lucide-file-text" :loading="saving" :disabled="!jobId || !sample">
          {{ saving ? '経歴を読み取っています…' : '読み取って登録する' }}
        </UButton>
      </form>
      <p class="mt-4 text-sm text-muted">登録後に、読み取った内容を確認して確定します。</p>
      <p class="text-sm text-muted">
        <template v-if="aiMethod === 'keyword'">「語句の一致」を選択中のため、AIはPDFを読み取りません。あらかじめ用意した読み取り結果を使います。</template>
        <template v-else-if="aiMethod === 'recorded'">以前にAIがPDFを読み取った結果を使います。</template>
        <template v-else>AI（{{ ai.model }}）がPDFを読み取ります。</template>
      </p>
    </UCard>
  </PageShell>
</template>
