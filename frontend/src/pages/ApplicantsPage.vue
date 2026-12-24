<script setup lang="ts">
import { ElButton, ElTag } from 'element-plus'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { listApplications, type ApplicationRow } from '../api/client'
import { applicationStatusLabel, sourceLabel } from '../labels'

const rows = ref<ApplicationRow[]>()
const error = ref('')
const router = useRouter()

async function load() {
  error.value = ''
  try {
    rows.value = (await listApplications()).applications
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
</script>

<template>
  <header>
    <h1>応募者</h1>
    <ElButton type="primary" @click="router.push('/applicants/new')">応募者を登録</ElButton>
  </header>
  <p v-if="error" class="card error" role="alert">
    {{ error }} <ElButton size="small" @click="load">再読み込み</ElButton>
  </p>
  <section v-if="rows" class="card">
    <h2>選考中・内定（{{ rows.length }}件）</h2>
    <p class="muted">選考が終了した応募は、各求人の詳細に表示します。</p>
    <p v-if="rows.length === 0" class="muted">選考中の応募はありません。</p>
    <div v-else class="table-wrap">
      <table>
        <thead>
          <tr><th>氏名</th><th>応募求人</th><th>応募経路</th><th>必須要件</th><th>選考状況</th></tr>
        </thead>
        <tbody>
          <tr v-for="a in rows" :key="a.applicationId">
            <td class="name">
              <RouterLink :to="`/candidates/${a.candidateId}`">{{ a.name }}</RouterLink>
              <ElTag v-if="!a.confirmed" type="warning" size="small">未確認</ElTag>
            </td>
            <td>{{ a.jobTitle }}</td>
            <td>{{ sourceLabel[a.source] }}</td>
            <td>
              <template v-if="a.mustMet !== null">{{ a.mustTotal }}件中 {{ a.mustMet }}件を充足</template>
              <span v-else class="muted">判定待ち</span>
            </td>
            <td>{{ applicationStatusLabel[a.status] }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<style scoped>
header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
}
table {
  min-width: 680px;
}
.name {
  white-space: nowrap;
}
.name a {
  margin-right: 8px;
  font-weight: 700;
}
</style>
