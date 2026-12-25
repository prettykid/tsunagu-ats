<script setup lang="ts">
import PageShell from '../components/PageShell.vue'
import SectionCard from '../components/SectionCard.vue'
import LoadError from '../components/LoadError.vue'
import { confirm } from '../confirm'
import { useNotify } from '../notify'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getSummary, resetDemo, type Summary } from '../api/client'

const router = useRouter()
const notify = useNotify()
const summary = ref<Summary>()
const error = ref('')
const resetting = ref(false)

const steps = [
  { title: '1. 求人を登録', text: '必須要件と歓迎要件を入力します。' },
  { title: '2. 応募者を選考', text: '要件ごとの判定と根拠を確認し、担当者が合否を決めます。' },
  { title: '3. 要件を見直す', text: '必須を歓迎に変えると、過去の応募者から何名が対象になるかを試算します。' },
  { title: '4. 過去の応募者と再会', text: '新たに対象になった人を、前回の理由とあわせて確認し、選考に追加します。' },
]

async function load() {
  error.value = ''
  try {
    summary.value = await getSummary()
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function reset() {
  const ok = await confirm({
    title: 'サンプルデータで初期化しますか？',
    message: '現在のデータをすべて削除し、サンプルデータに置き換えます。この操作は取り消せません。',
    confirmLabel: '初期化する',
    danger: true,
  })
  if (!ok) return
  resetting.value = true
  try {
    summary.value = await resetDemo()
    notify.success('サンプルデータで初期化しました。')
  } catch (e) {
    notify.error((e as Error).message)
  } finally {
    resetting.value = false
  }
}

onMounted(load)
</script>

<template>
  <PageShell title="ホーム">
    <section>
      <h2 class="text-2xl font-bold">過去の応募者とのご縁を、次の求人へ</h2>
      <p class="mt-1 text-muted">求人の要件を変えると、過去の応募者のうち何名が対象になるかを試算できる、採用管理システムのPoCです。</p>
      <UButton class="mt-4" size="lg" trailing-icon="i-lucide-arrow-right" @click="router.push('/jobs')">求人一覧へ</UButton>
    </section>

    <ol class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <li v-for="s in steps" :key="s.title">
        <UCard class="h-full">
          <h3 class="font-semibold">{{ s.title }}</h3>
          <p class="mt-1 text-sm text-muted">{{ s.text }}</p>
        </UCard>
      </li>
    </ol>

    <LoadError v-if="error" :message="error" @retry="load" />
    <SectionCard v-else-if="summary" title="現在のデータ">
      <dl class="flex flex-wrap gap-x-10 gap-y-3">
        <div><dt class="text-sm text-muted">求人</dt><dd class="text-2xl font-bold">{{ summary.jobs }}件</dd></div>
        <div><dt class="text-sm text-muted">応募者</dt><dd class="text-2xl font-bold">{{ summary.candidates }}名</dd></div>
      </dl>
      <h3 class="mt-5 mb-1 text-sm font-semibold">応募者{{ summary.candidates }}名の現在の状況</h3>
      <dl class="flex flex-wrap gap-x-10 gap-y-3">
        <div><dt class="text-sm text-muted">選考中</dt><dd class="text-2xl font-bold">{{ summary.inProgress }}名</dd></div>
        <div><dt class="text-sm text-muted">内定</dt><dd class="text-2xl font-bold">{{ summary.offered }}名</dd></div>
        <div><dt class="text-sm text-muted">タレントプール</dt><dd class="text-2xl font-bold">{{ summary.talentPool }}名</dd></div>
        <div><dt class="text-sm text-muted">プール対象外</dt><dd class="text-2xl font-bold">{{ summary.excluded }}名</dd></div>
      </dl>
      <template v-if="summary.demoMode">
        <p class="mt-5 text-sm text-muted">架空の求人・応募者・判定結果を読み込みます。APIキーがなくても試せます。</p>
        <p class="mb-3 text-sm text-error">現在のデータはすべて削除されます。実行前に確認画面を表示します。</p>
        <UButton variant="subtle" icon="i-lucide-rotate-ccw" :loading="resetting" @click="reset">サンプルデータで初期化</UButton>
      </template>
    </SectionCard>
  </PageShell>
</template>
