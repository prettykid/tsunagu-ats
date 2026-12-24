<script setup lang="ts">
import { ElButton } from 'element-plus'
import { onMounted, ref } from 'vue'
import { listExcluded, type PoolMember } from '../api/client'
import { yearMonth } from '../labels'

const members = ref<PoolMember[]>()
const error = ref('')

async function load() {
  error.value = ''
  try {
    members.value = (await listExcluded()).members
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
</script>

<template>
  <h1>プール対象外</h1>
  <p v-if="error" class="card error" role="alert">
    {{ error }} <ElButton size="small" @click="load">再読み込み</ElButton>
  </p>
  <section v-if="members" class="card">
    <h2>プール対象外の人（{{ members.length }}名）</h2>
    <p class="muted">
      「プールに残さない」を選んだ人と、タレントプールから削除した人です。求人要件シミュレーターの試算には含めません。
    </p>
    <p v-if="members.length === 0" class="empty">対象の人はいません。</p>
    <div v-else class="table-wrap">
      <table>
        <thead>
          <tr><th>氏名</th><th>前回の応募</th><th>時期</th><th>前回の理由</th></tr>
        </thead>
        <tbody>
          <tr v-for="m in members" :key="m.candidateId">
            <td class="nowrap">
              <RouterLink :to="`/candidates/${m.candidateId}?from=excluded`">{{ m.name }}</RouterLink>
            </td>
            <td>{{ m.lastJobTitle }}</td>
            <td class="nowrap">{{ yearMonth(m.lastDecidedOn) }}</td>
            <td>{{ m.lastReason }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<style scoped>
table {
  min-width: 640px;
}
.empty {
  margin-top: 12px;
}
.nowrap {
  white-space: nowrap;
}
td a {
  font-weight: 700;
}
</style>
