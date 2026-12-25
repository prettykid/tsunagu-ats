<script setup lang="ts">
import SectionCard from '../components/SectionCard.vue'
import LoadError from '../components/LoadError.vue'
import PersonAvatar from '../components/PersonAvatar.vue'
import { confirm } from '../confirm'
import { useNotify } from '../notify'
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
const notify = useNotify()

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
    { title: '必須要件を満たす人', note: '', candidates: of('matched') },
    {
      title: '必須要件に不明点がある人',
      note: '不足はありませんが、経歴に記載がなく判断できない必須要件があります。',
      candidates: of('needs_check'),
    },
  ].filter((g) => g.candidates.length > 0)
})
/** 何を確認すればよいか分かるように、不明な必須要件を示す。 */
const unknowns = (c: SimulationCandidate) =>
  evidence(c.items)
    .filter((i) => i.kind === 'must' && i.verdict === 'unknown')
    .map((i) => i.text)
    .join('、')
/** 人数の合計が過去の応募者の総数と一致するように、内訳をすべて示す。 */
const breakdown = computed(() => {
  if (!result.value) return []
  const { simulated, unevaluated } = result.value
  const { current } = result.value
  return [
    { label: '必須要件を満たす', count: simulated.matched, before: current.matched, icon: 'i-lucide-circle-check', color: 'text-success' },
    { label: '必須要件に不明点がある', count: simulated.needsCheck, icon: 'i-lucide-circle-help', color: 'text-warning' },
    { label: '必須要件に不足がある', count: simulated.excluded, icon: 'i-lucide-circle-x', color: 'text-error' },
    { label: 'この求人とは未照合', count: unevaluated.length, icon: 'i-lucide-circle-dashed', color: 'text-muted' },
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
    notify.success(`${targets.length}名を照合しました。`)
  } catch (e) {
    notify.error((e as Error).message)
  } finally {
    progress.value = ''
    busy.value = false
    void run()
  }
}

async function apply() {
  const ok = await confirm({
    title: 'この条件を求人に反映しますか？',
    message: '要件の文章は変えず、必須と歓迎の区分だけを変更します。保存済みの判定はそのまま使えます。',
    confirmLabel: '反映する',
  })
  if (!ok) return
  busy.value = true
  try {
    const saved = await setMustRequirements(props.job.id, mustIds.value)
    notify.success('求人の要件に反映しました。')
    emit('updated', saved)
  } catch (e) {
    notify.error((e as Error).message)
  } finally {
    busy.value = false
  }
}

async function add(c: SimulationCandidate) {
  busy.value = true
  try {
    const saved = await addToSelection(props.job.id, c.candidateId)
    notify.success(`${c.name}さんを書類選考に追加しました。`)
    emit('updated', saved)
  } catch (e) {
    notify.error((e as Error).message)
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
  <section class="simulator flex flex-col gap-4">
    <div>
      <h2 class="text-lg font-semibold">求人要件シミュレーター</h2>
      <p class="text-sm text-muted">必須を歓迎に変えると、過去の応募者から何名が対象になるかを試算します。切り替えただけでは求人は変わりません。</p>
    </div>
    <LoadError v-if="error" :message="error" @retry="run" />

    <template v-if="result">
      <div class="counts grid grid-cols-2 gap-3 lg:grid-cols-4" aria-live="polite">
        <UCard v-for="(b, k) in breakdown" :key="b.label" :class="k === 0 ? 'matched ring-2 ring-primary' : ''" :ui="{ body: 'p-4 sm:p-4' }">
          <p class="flex items-center gap-1.5 text-sm text-muted"><UIcon :name="b.icon" :class="['size-4 shrink-0', b.color]" />{{ b.label }}</p>
          <p class="mt-1 text-base font-medium tabular-nums">
            <span v-if="changed && b.before !== undefined" class="text-muted">{{ b.before }}名 → </span><span class="number text-3xl font-bold">{{ b.count }}</span>名
          </p>
        </UCard>
      </div>
      <p class="breakdown text-sm text-muted">ほかの求人に応募した {{ total }}名の内訳です。</p>
      <p v-if="result.unevaluated.length" class="flex flex-wrap items-center gap-3 text-sm">
        <UButton variant="subtle" icon="i-lucide-refresh-cw" :loading="busy" @click="matchAll">
          未照合の{{ result.unevaluated.length }}名を照合する（{{ methodLabel[aiMethod] }}）
        </UButton>
        <span class="text-muted" role="status">{{ progress || '照合すると、上の人数に加わります。' }}</span>
      </p>

      <div class="grid items-start gap-6 lg:grid-cols-[5fr_6fr]">
        <SectionCard title="要件" flush>
          <ul class="requirements rows">
            <li v-for="r in rows" :key="r.id" class="flex items-center justify-between gap-4">
              <div>
                <p class="font-medium">{{ r.text }}</p>
                <p v-if="r.effect && r.effect.matchedIfRelaxed !== null" class="effect mt-0.5 flex items-center gap-2 text-sm text-muted">
                  歓迎にすると {{ r.effect.matchedIfRelaxed }}名
                  <UBadge v-if="r.effect.largest" size="sm" variant="subtle">影響が最大</UBadge>
                </p>
              </div>
              <UFieldGroup size="sm" :aria-label="r.text" role="group">
                <UButton :color="r.must ? 'primary' : 'neutral'" :variant="r.must ? 'solid' : 'outline'" :aria-pressed="r.must" @click="r.must || setMust(r.id, true)">必須</UButton>
                <UButton :color="r.must ? 'neutral' : 'primary'" :variant="r.must ? 'outline' : 'solid'" :aria-pressed="!r.must" :disabled="r.must && mustIds.length === 1" @click="r.must && setMust(r.id, false)">歓迎</UButton>
              </UFieldGroup>
            </li>
          </ul>
          <div class="flex flex-wrap gap-2 border-t border-default px-5 py-4">
            <UButton icon="i-lucide-check" :disabled="!changed" :loading="busy" @click="apply">この条件を求人に反映</UButton>
            <UButton color="neutral" variant="ghost" :disabled="!changed || busy" @click="reset">元に戻す</UButton>
          </div>
        </SectionCard>

        <div class="flex flex-col gap-4">
          <p v-if="groups.length === 0" class="text-sm text-muted">この条件に合う過去の応募者はいません。</p>
          <p v-else-if="addDisabledReason" class="text-sm text-muted">{{ addDisabledReason }}</p>
          <SectionCard v-for="g in groups" :key="g.title" class="group-card" :title="g.title" :count="`${g.candidates.length}名`" :note="g.note" flush>
            <ul class="rows">
              <li v-for="c in g.candidates" :key="c.candidateId" class="person">
                <div class="flex flex-wrap items-center gap-3">
                  <PersonAvatar :name="c.name" />
                  <div class="min-w-0 flex-1">
                    <p class="flex items-center gap-2">
                      <RouterLink :to="`/candidates/${c.candidateId}?from=job&jobId=${job.id}`" class="link">{{ c.name }}</RouterLink>
                      <UBadge v-if="c.isNew" color="success" variant="subtle" size="sm">新たに対象</UBadge>
                    </p>
                    <p v-if="c.category === 'needs_check'" class="text-sm font-medium text-amber-700">不明：{{ unknowns(c) }}</p>
                    <p class="text-sm text-muted">前回：{{ c.lastJobTitle }}・{{ yearMonth(c.lastDecidedOn) }}　{{ c.lastReason }}</p>
                  </div>
                  <UButton color="neutral" variant="outline" size="sm" icon="i-lucide-user-plus" :disabled="busy || addDisabledReason !== ''" @click="add(c)">
                    選考に追加
                  </UButton>
                </div>
                <details class="mt-1 pl-12">
                  <summary class="w-fit cursor-pointer text-sm text-primary">根拠を見る</summary>
                  <EvidenceList :items="evidence(c.items)" />
                  <p class="text-sm text-muted">判定方法：{{ modelLabel(c.model) }}</p>
                </details>
              </li>
            </ul>
          </SectionCard>
          <SectionCard v-if="result.unevaluated.length" title="この求人とは未照合の人" :count="`${result.unevaluated.length}名`" note="ほかの求人に応募した人で、この求人の要件とはまだ照合していません。" flush>
            <ul class="rows">
              <li v-for="c in result.unevaluated" :key="c.candidateId" class="flex items-center gap-3">
                <PersonAvatar :name="c.name" />
                <div>
                  <RouterLink :to="`/candidates/${c.candidateId}?from=job&jobId=${job.id}`" class="link">{{ c.name }}</RouterLink>
                  <p class="text-sm text-muted">前回：{{ c.lastJobTitle }}・{{ yearMonth(c.lastDecidedOn) }}　{{ c.lastReason }}</p>
                </div>
              </li>
            </ul>
          </SectionCard>
        </div>
      </div>
    </template>
  </section>
</template>
