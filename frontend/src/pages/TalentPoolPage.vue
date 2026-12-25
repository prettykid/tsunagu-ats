<script setup lang="ts">
import PageShell from '../components/PageShell.vue'
import SectionCard from '../components/SectionCard.vue'
import LoadError from '../components/LoadError.vue'
import PersonAvatar from '../components/PersonAvatar.vue'
import { confirm } from '../confirm'
import { useNotify } from '../notify'
import { onMounted, ref } from 'vue'
import { listPool, removeFromPool, type PoolMember } from '../api/client'
import { yearMonth } from '../labels'

const members = ref<PoolMember[]>()
const limit = ref(0)
const error = ref('')
const notify = useNotify()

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
  const ok = await confirm({
    title: `${m.name}さんをプールから削除しますか？`,
    message: '「プール対象外」に移り、今後の求人要件の試算対象から外れます。応募の履歴は残ります。この操作は取り消せません。',
    confirmLabel: '削除する',
    danger: true,
  })
  if (!ok) return
  try {
    await removeFromPool(m.candidateId)
    notify.success('「プール対象外」に移しました。')
  } catch (e) {
    notify.error((e as Error).message)
  }
  await load()
}

onMounted(load)
</script>

<template>
  <PageShell title="タレントプール">
    <LoadError v-if="error" :message="error" @retry="load" />
    <SectionCard
      v-if="members"
      title="過去の応募者"
      :count="`${members.length}名`"
      :note="`求人要件シミュレーターの試算対象になる人です。選考中の人は表示しません。登録できるのは${limit}名までです。`"
      flush
    >
      <p v-if="members.length === 0" class="px-5 py-4 text-sm text-muted">対象の人はまだいません。</p>
      <div v-else class="overflow-x-auto">
        <table class="data-table min-w-190">
          <thead>
            <tr><th>氏名</th><th>前回の応募</th><th>時期</th><th>前回の理由</th><th></th></tr>
          </thead>
          <tbody>
            <tr v-for="m in members" :key="m.candidateId">
              <td class="whitespace-nowrap">
                <span class="flex items-center gap-3">
                  <PersonAvatar :name="m.name" />
                  <RouterLink :to="`/candidates/${m.candidateId}?from=pool`" class="link">{{ m.name }}</RouterLink>
                </span>
              </td>
              <td>{{ m.lastJobTitle }}</td>
              <td class="whitespace-nowrap">{{ yearMonth(m.lastDecidedOn) }}</td>
              <td>{{ m.lastReason }}</td>
              <td class="whitespace-nowrap">
                <UButton color="error" variant="soft" size="sm" @click="remove(m)">プールから削除</UButton>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </SectionCard>
  </PageShell>
</template>
