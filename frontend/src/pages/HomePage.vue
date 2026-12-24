<script setup lang="ts">
import { ElButton, ElMessage, ElMessageBox } from 'element-plus'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getSummary, resetDemo, type Summary } from '../api/client'

const router = useRouter()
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
  try {
    await ElMessageBox.confirm(
      '現在のデータをすべて削除し、サンプルデータに置き換えます。この操作は取り消せません。',
      'サンプルデータで初期化しますか？',
      { confirmButtonText: '初期化する', cancelButtonText: 'キャンセル', type: 'warning' },
    )
  } catch {
    return
  }
  resetting.value = true
  try {
    summary.value = await resetDemo()
    ElMessage.success('サンプルデータで初期化しました。')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    resetting.value = false
  }
}

onMounted(load)
</script>

<template>
  <h1>過去の応募者とのご縁を、次の求人へ</h1>
  <p class="lead">求人の要件を変えると、過去の応募者のうち何名が対象になるかを試算できる、採用管理システムのPoCです。</p>
  <ElButton type="primary" size="large" @click="router.push('/jobs')">求人一覧へ</ElButton>

  <ol class="steps">
    <li v-for="s in steps" :key="s.title" class="card">
      <h2>{{ s.title }}</h2>
      <p>{{ s.text }}</p>
    </li>
  </ol>

  <p v-if="error" class="card error" role="alert">
    {{ error }} <ElButton size="small" @click="load">再読み込み</ElButton>
  </p>
  <section v-else-if="summary" class="card">
    <h2>現在のデータ</h2>
    <dl>
      <div><dt>求人</dt><dd>{{ summary.jobs }}件</dd></div>
      <div><dt>応募者</dt><dd>{{ summary.candidates }}名</dd></div>
    </dl>
    <h3>応募者{{ summary.candidates }}名の現在の状況</h3>
    <dl>
      <div><dt>選考中</dt><dd>{{ summary.inProgress }}名</dd></div>
      <div><dt>内定</dt><dd>{{ summary.offered }}名</dd></div>
      <div><dt>タレントプール</dt><dd>{{ summary.talentPool }}名</dd></div>
      <div><dt>プール対象外</dt><dd>{{ summary.excluded }}名</dd></div>
    </dl>
    <template v-if="summary.demoMode">
      <p class="muted">架空の求人・応募者・判定結果を読み込みます。APIキーがなくても試せます。</p>
      <p class="warning">現在のデータはすべて削除されます。実行前に確認画面を表示します。</p>
      <ElButton type="primary" plain :loading="resetting" @click="reset">サンプルデータで初期化</ElButton>
    </template>
  </section>
</template>

<style scoped>
.lead {
  margin-bottom: 16px;
}
.steps {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 16px;
  margin: 28px 0;
  padding: 0;
  list-style: none;
}
h3 {
  margin: 0 0 4px;
  font-size: 15px;
}
dl {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 40px;
  margin: 0 0 16px;
}
dt {
  color: var(--muted);
  font-size: 14px;
}
dd {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
}
.warning {
  color: var(--danger);
  margin-bottom: 12px;
}
</style>
