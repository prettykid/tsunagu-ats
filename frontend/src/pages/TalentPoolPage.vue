<script setup lang="ts">
import { ElButton, ElMessage, ElMessageBox } from 'element-plus'
import { onMounted, ref } from 'vue'
import { listPool, removeFromPool, type PoolMember } from '../api/client'
import { yearMonth } from '../labels'

const members = ref<PoolMember[]>()
const limit = ref(0)
const error = ref('')

async function load() {
  error.value = ''
  try {
    const res = await listPool()
    members.value = res.members
    limit.value = res.limit
  } catch (e) {
    error.value = (e as Error).message
  }
}

async function remove(m: PoolMember) {
  try {
    await ElMessageBox.confirm(
      '「プール対象外」に移り、今後の求人要件の試算対象から外れます。応募の履歴は残ります。この操作は取り消せません。',
      `${m.name}さんをプールから削除しますか？`,
      { confirmButtonText: '削除する', cancelButtonText: 'キャンセル', confirmButtonClass: 'el-button--danger', type: 'warning' },
    )
  } catch {
    return
  }
  try {
    await removeFromPool(m.candidateId)
    ElMessage.success('「プール対象外」に移しました。')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
  await load()
}

onMounted(load)
</script>

<template>
  <h1>タレントプール</h1>
  <p v-if="error" class="card error" role="alert">
    {{ error }} <ElButton size="small" @click="load">再読み込み</ElButton>
  </p>
  <section v-if="members" class="card">
    <h2>過去の応募者（{{ members.length }}名）</h2>
    <p class="muted">求人要件シミュレーターの試算対象になる人です。選考中の人は表示しません。登録できるのは{{ limit }}名までです。</p>
    <p v-if="members.length === 0">対象の人はまだいません。</p>
    <div v-else class="table-wrap">
      <table>
        <thead>
          <tr><th>氏名</th><th>前回の応募</th><th>時期</th><th>前回の理由</th><th></th></tr>
        </thead>
        <tbody>
          <tr v-for="m in members" :key="m.candidateId">
            <td class="nowrap">
              <RouterLink :to="`/candidates/${m.candidateId}?from=pool`">{{ m.name }}</RouterLink>
            </td>
            <td>{{ m.lastJobTitle }}</td>
            <td class="nowrap">{{ yearMonth(m.lastDecidedOn) }}</td>
            <td>{{ m.lastReason }}</td>
            <td class="nowrap">
              <ElButton type="danger" plain size="small" @click="remove(m)">プールから削除</ElButton>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<style scoped>
table {
  min-width: 760px;
}
.nowrap {
  white-space: nowrap;
}
td a {
  font-weight: 700;
}
</style>
