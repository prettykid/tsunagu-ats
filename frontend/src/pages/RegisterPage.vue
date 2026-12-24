<script setup lang="ts">
import { ElAlert, ElButton, ElForm, ElFormItem, ElRadio, ElRadioGroup } from 'element-plus'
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
  <nav class="breadcrumb" aria-label="パンくず"><RouterLink to="/applicants">応募者一覧</RouterLink> › 応募者を登録</nav>
  <h1>応募者を登録</h1>
  <p v-if="loadError" class="card error" role="alert">
    {{ loadError }} <ElButton size="small" @click="load">再読み込み</ElButton>
  </p>
  <section v-if="ai && jobs" class="card">
    <ElForm label-position="top" :disabled="saving" @submit.prevent="submit">
      <ElFormItem label="応募先の求人" required>
        <p v-if="openJobs.length === 0" class="muted">募集中の求人がありません。</p>
        <ElRadioGroup v-model="jobId" class="stack">
          <ElRadio v-for="j in openJobs" :key="j.id" :value="j.id" :disabled="isFull(j)">
            {{ j.title }}<template v-if="isFull(j)">（選考中が上限の{{ MAX_ACTIVE_PER_JOB }}名）</template>
          </ElRadio>
        </ElRadioGroup>
      </ElFormItem>
      <ElFormItem label="応募経路" required>
        <ElRadioGroup v-model="source">
          <ElRadio v-for="s in sources" :key="s" :value="s">{{ sourceLabel[s] }}</ElRadio>
        </ElRadioGroup>
      </ElFormItem>
      <ElFormItem label="職務経歴書（架空のサンプル）" required>
        <ElRadioGroup v-model="sample" class="samples">
          <div v-for="s in ai.samples" :key="s.file">
            <ElRadio :value="s.file">{{ s.label }}</ElRadio>
            <a :href="`/api/samples/${s.file}`" target="_blank" rel="noopener">PDFを見る</a>
            <p class="muted">{{ s.note }}</p>
          </div>
        </ElRadioGroup>
      </ElFormItem>
      <ElAlert v-if="error" class="notice" type="error" :closable="false" :title="error" />
      <ElButton type="primary" native-type="submit" :loading="saving" :disabled="!jobId || !sample">
        {{ saving ? '経歴を読み取っています…' : '読み取って登録する' }}
      </ElButton>
    </ElForm>
    <p class="muted hint">登録後に、読み取った内容を確認して確定します。</p>
    <p class="muted hint">
      <template v-if="aiMethod === 'keyword'">「語句の一致」を選択中のため、AIはPDFを読み取りません。あらかじめ用意した読み取り結果を使います。</template>
      <template v-else-if="aiMethod === 'recorded'">以前にAIがPDFを読み取った結果を使います。</template>
      <template v-else>AI（{{ ai.model }}）がPDFを読み取ります。</template>
    </p>
  </section>
</template>

<style scoped>
section {
  max-width: 640px;
}
.stack,
.samples {
  display: grid;
}
.samples {
  width: 100%;
}
.samples > div {
  padding: 8px 0;
  border-bottom: 1px solid var(--line);
}
.samples > div:last-child {
  border-bottom: 0;
}
/* ElRadioGroupが文字の大きさを0にするため、指定し直す */
.samples a {
  font-size: 14px;
}
.samples p {
  margin: 0;
  padding-left: 22px;
  font-size: 14px;
  line-height: 1.6;
}
.notice {
  margin-bottom: 16px;
}
.hint {
  margin-top: 12px;
  font-size: 14px;
}
</style>
