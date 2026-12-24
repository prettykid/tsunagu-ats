<script setup lang="ts">
import { ElButton, ElMessage, ElMessageBox, ElRadioButton, ElRadioGroup, ElTag } from 'element-plus'
import { computed, ref, watch } from 'vue'
import {
  addToSelection,
  matchCandidate,
  setMustRequirements,
  simulate,
  type JobDetail,
  type Simulation,
  type SimulationCandidate,
} from '../api/client'
import { aiMethod, methodLabel, modelLabel } from '../aiMethod'
import { MAX_ACTIVE_PER_JOB, yearMonth } from '../labels'
import EvidenceList from './EvidenceList.vue'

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
/** 人数の合計が過去の応募者の総数と一致するように、内訳をすべて示す。 */
const breakdown = computed(() => {
  if (!result.value) return []
  const { simulated, unevaluated } = result.value
  return [
    { label: '必須をすべて満たす', count: simulated.matched },
    { label: '確認が必要', count: simulated.needsCheck },
    { label: '満たさない必須がある', count: simulated.excluded },
    { label: 'この求人とは未照合', count: unevaluated.length },
  ]
})
const total = computed(() => breakdown.value.reduce((sum, b) => sum + b.count, 0))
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

const progress = ref('')
/** 1名ずつ照合する。途中で失敗しても、終わった人の判定は残る。 */
async function matchAll() {
  const jobId = props.job.id
  const targets = result.value?.unevaluated ?? []
  const method = aiMethod.value // 途中で切り替えても、最後まで同じ方法を使う
  busy.value = true
  try {
    for (const [i, c] of targets.entries()) {
      progress.value = `${targets.length}名のうち ${i + 1}人目を照合しています…`
      await matchCandidate(jobId, c.candidateId, method)
      if (jobId !== props.job.id) return
    }
    ElMessage.success(`${targets.length}名を照合しました。`)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    progress.value = ''
    busy.value = false
    void run()
  }
}

async function apply() {
  try {
    await ElMessageBox.confirm(
      '要件の文章は変えず、必須と歓迎の区分だけを変更します。保存済みの判定はそのまま使えます。',
      'この条件を求人に反映しますか？',
      { confirmButtonText: '反映する', cancelButtonText: 'キャンセル' },
    )
  } catch {
    return
  }
  busy.value = true
  try {
    const saved = await setMustRequirements(props.job.id, mustIds.value)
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

/** 要件の文章と、試算した条件での区分を加える。必須を先に並べる。 */
function evidence(items: SimulationCandidate['items']) {
  const rows = items.map((i) => ({
    ...i,
    text: props.job.requirements.find((r) => r.id === i.requirementId)?.text ?? '',
    kind: result.value?.requirements.find((r) => r.requirementId === i.requirementId)?.must ? ('must' as const) : ('want' as const),
  }))
  return [...rows.filter((r) => r.kind === 'must'), ...rows.filter((r) => r.kind === 'want')]
}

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
        <p class="muted breakdown">
          ほかの求人に応募した {{ total }}名の内訳：<span v-for="b in breakdown" :key="b.label">{{ b.label }} {{ b.count }}名</span>
        </p>
      </div>
      <p v-if="result.unevaluated.length" class="rematch">
        <ElButton type="primary" plain :loading="busy" @click="matchAll">未照合の{{ result.unevaluated.length }}名を照合する（{{ methodLabel[aiMethod] }}）</ElButton>
        <span class="muted" role="status">{{ progress || '照合すると、上の人数に加わります。' }}</span>
      </p>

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
                <RouterLink :to="`/candidates/${c.candidateId}?from=job&jobId=${job.id}`">{{ c.name }}</RouterLink>
                <ElTag v-if="c.isNew" type="success" size="small" effect="dark">新たに対象</ElTag>
                <p class="muted">
                  前回：{{ c.lastJobTitle }}・{{ yearMonth(c.lastDecidedOn) }}　{{ c.lastReason }}
                </p>
              </div>
              <ElButton :disabled="busy || addDisabledReason !== ''" @click="add(c)">選考に追加</ElButton>
            </div>
            <details>
              <summary>根拠を見る</summary>
              <EvidenceList :items="evidence(c.items)" />
              <p class="muted method">判定方法：{{ modelLabel(c.model) }}</p>
            </details>
          </li>
        </ul>
      </div>
      <div v-if="result.unevaluated.length" class="group">
        <h3>この求人とは未照合の人（{{ result.unevaluated.length }}名）</h3>
        <p class="muted">ほかの求人に応募した人で、この求人の要件とはまだ照合していません。</p>
        <ul>
          <li v-for="c in result.unevaluated" :key="c.candidateId" class="person">
            <div>
              <RouterLink :to="`/candidates/${c.candidateId}?from=job&jobId=${job.id}`">{{ c.name }}</RouterLink>
              <p class="muted">前回：{{ c.lastJobTitle }}・{{ yearMonth(c.lastDecidedOn) }}　{{ c.lastReason }}</p>
            </div>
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
.rematch {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  margin-bottom: 16px;
  font-size: 14px;
}
.breakdown {
  font-size: 14px;
}
.breakdown span + span::before {
  content: '・';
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
.method {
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
.person a {
  margin-right: 8px;
  font-weight: 700;
}
.person p {
  font-size: 14px;
}
summary {
  width: fit-content;
  color: var(--el-color-primary);
  font-size: 14px;
  cursor: pointer;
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
