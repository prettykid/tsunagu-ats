<script setup lang="ts">
import { ElButton, ElMessage, ElRadioButton, ElRadioGroup, ElTag } from 'element-plus'
import { computed, ref, watch } from 'vue'
import {
  addToSelection,
  simulate,
  updateJob,
  type JobDetail,
  type Simulation,
  type SimulationCandidate,
} from '../api/client'
import { MAX_ACTIVE_PER_JOB } from '../labels'
import VerdictTag from './VerdictTag.vue'

const props = defineProps<{ job: JobDetail }>()
const emit = defineEmits<{ updated: [job: JobDetail] }>()

const mustIds = ref<number[]>([])
const result = ref<Simulation>()
const error = ref('')
const busy = ref(false)

const savedIds = computed(() => props.job.requirements.filter((r) => r.kind === 'must').map((r) => r.id))
const changed = computed(
  () => mustIds.value.length !== savedIds.value.length || savedIds.value.some((id) => !mustIds.value.includes(id)),
)
const rows = computed(() =>
  props.job.requirements.map((r) => ({
    ...r,
    must: mustIds.value.includes(r.id),
    effect: result.value?.requirements.find((e) => e.requirementId === r.id),
  })),
)
const groups = computed(() => {
  const of = (category: SimulationCandidate['category']) =>
    result.value?.candidates.filter((c) => c.category === category) ?? []
  return [
    { title: '必須をすべて満たす人', note: '', candidates: of('matched') },
    { title: '確認が必要な人', note: '経歴に記載がなく、判断できない必須要件があります。', candidates: of('needs_check') },
  ].filter((g) => g.candidates.length > 0)
})
const addDisabledReason = computed(() => {
  if (props.job.status !== 'open') return '募集終了の求人のため、選考には追加できません。'
  if (props.job.activeCount >= MAX_ACTIVE_PER_JOB) return `選考中の応募者が上限の${MAX_ACTIVE_PER_JOB}名に達しています。`
  return ''
})

let latest = 0
async function run() {
  const turn = ++latest
  error.value = ''
  try {
    const res = await simulate(props.job.id, mustIds.value)
    // 素早く切り替えたとき、古い結果で上書きしない。
    if (turn === latest) result.value = res
  } catch (e) {
    if (turn === latest) error.value = (e as Error).message
  }
}

function setMust(id: number, must: boolean) {
  mustIds.value = must ? [...mustIds.value, id] : mustIds.value.filter((v) => v !== id)
  void run()
}

function reset() {
  mustIds.value = [...savedIds.value]
  void run()
}

async function apply() {
  busy.value = true
  try {
    const { id, title, description, status, requirements } = props.job
    const saved = await updateJob(id, {
      title,
      description,
      status,
      requirements: requirements.map((r) => ({ kind: mustIds.value.includes(r.id) ? 'must' : 'want', text: r.text })),
    })
    ElMessage.success('求人の要件に反映しました。')
    emit('updated', saved)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    busy.value = false
  }
}

async function add(c: SimulationCandidate) {
  busy.value = true
  try {
    const saved = await addToSelection(props.job.id, c.candidateId)
    ElMessage.success(`${c.name}さんを書類選考に追加しました。`)
    emit('updated', saved)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    busy.value = false
  }
}

const requirementText = (id: number) => props.job.requirements.find((r) => r.id === id)?.text ?? ''
const yearMonth = (date: string) => date.slice(0, 7).replace('-', '/')

// 要件が変わったら試算をやり直す。応募者の追加だけなら、切り替えた条件を保つ。
watch(
  () => props.job,
  (job, old) => {
    const key = (j?: JobDetail) => j?.requirements.map((r) => `${r.id}:${r.kind}`).join()
    if (key(job) !== key(old)) mustIds.value = [...savedIds.value]
    void run()
  },
  { immediate: true },
)
</script>

<template>
  <section>
    <h2>求人要件シミュレーター</h2>
    <p class="muted">必須を歓迎に変えると、過去の応募者から何名が対象になるかを試算します。切り替えただけでは求人は変わりません。</p>
    <p v-if="error" class="error" role="alert">{{ error }} <ElButton size="small" @click="run">再試行</ElButton></p>

    <template v-if="result">
      <div class="counts" aria-live="polite">
        <p>
          必須をすべて満たす過去の応募者
          <strong>
            <template v-if="changed">{{ result.current.matched }}名 → </template>
            <span class="number">{{ result.simulated.matched }}</span>名
          </strong>
        </p>
        <p class="muted">ほかに確認が必要 {{ result.simulated.needsCheck }}名</p>
        <p v-if="result.unevaluated" class="muted">未照合 {{ result.unevaluated }}名（人数に含みません）</p>
      </div>

      <ul class="requirements">
        <li v-for="r in rows" :key="r.id">
          <span class="text">{{ r.text }}</span>
          <ElRadioGroup
            :model-value="r.must"
            :aria-label="r.text"
            size="small"
            @update:model-value="setMust(r.id, $event as boolean)"
          >
            <ElRadioButton :value="true">必須</ElRadioButton>
            <ElRadioButton :value="false" :disabled="r.must && mustIds.length === 1">歓迎</ElRadioButton>
          </ElRadioGroup>
          <span class="effect">
            <template v-if="r.effect && r.effect.matchedIfRelaxed !== null">
              歓迎にすると {{ r.effect.matchedIfRelaxed }}名
              <ElTag v-if="r.effect.largest" size="small">影響が最大</ElTag>
            </template>
          </span>
        </li>
      </ul>
      <div class="actions">
        <ElButton type="primary" :disabled="!changed" :loading="busy" @click="apply">この条件を求人に反映</ElButton>
        <ElButton :disabled="!changed || busy" @click="reset">元に戻す</ElButton>
      </div>

      <p v-if="groups.length === 0" class="muted">この条件に合う過去の応募者はいません。</p>
      <p v-else-if="addDisabledReason" class="muted">{{ addDisabledReason }}</p>
      <div v-for="g in groups" :key="g.title" class="group">
        <h3>{{ g.title }}（{{ g.candidates.length }}名）</h3>
        <p v-if="g.note" class="muted">{{ g.note }}</p>
        <ul>
          <li v-for="c in g.candidates" :key="c.candidateId">
            <div class="person">
              <div>
                <strong>{{ c.name }}</strong>
                <ElTag v-if="c.isNew" type="success" size="small" effect="dark">新たに対象</ElTag>
                <p class="muted">
                  前回：{{ c.lastJobTitle }}・{{ yearMonth(c.lastDecidedOn) }}　{{ c.lastReason }}
                </p>
              </div>
              <ElButton :disabled="busy || addDisabledReason !== ''" @click="add(c)">選考に追加</ElButton>
            </div>
            <details>
              <summary>根拠を見る</summary>
              <ul class="evidence">
                <li v-for="i in c.items" :key="i.requirementId">
                  <VerdictTag :verdict="i.verdict" />
                  <div>
                    {{ requirementText(i.requirementId) }}
                    <p class="muted">{{ i.evidence ? `「${i.evidence}」` : '経歴に記載がありません。' }}</p>
                  </div>
                </li>
              </ul>
            </details>
          </li>
        </ul>
      </div>
    </template>
  </section>
</template>

<style scoped>
section {
  border-color: var(--el-color-primary);
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
h3 {
  margin: 0;
  font-size: 15px;
}
.counts {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0 24px;
  margin: 12px 0;
}
.number {
  color: var(--el-color-primary);
  font-size: 32px;
}
.requirements li {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto 210px;
  align-items: center;
  gap: 16px;
  padding: 10px 0;
  border-top: 1px solid var(--line);
}
.effect {
  font-size: 14px;
}
.actions {
  padding: 14px 0 20px;
  border-top: 1px solid var(--line);
}
.group {
  margin-top: 16px;
}
.group > ul > li {
  padding: 12px 0;
  border-bottom: 1px solid var(--line);
}
.group > ul > li:last-child {
  border-bottom: 0;
}
.person {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
.person strong {
  margin-right: 8px;
}
.person p,
.evidence p {
  font-size: 14px;
}
summary {
  width: fit-content;
  color: var(--el-color-primary);
  font-size: 14px;
  cursor: pointer;
}
.evidence li {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 6px 0;
}
@media (max-width: 720px) {
  .requirements li {
    grid-template-columns: minmax(0, 1fr) auto;
  }
  .effect {
    grid-column: 1 / -1;
  }
  .person {
    align-items: flex-start;
    flex-direction: column;
    gap: 8px;
  }
}
</style>
