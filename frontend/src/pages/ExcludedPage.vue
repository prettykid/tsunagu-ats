<script setup lang="ts">
import PageShell from '../components/PageShell.vue'
import SectionCard from '../components/SectionCard.vue'
import LoadError from '../components/LoadError.vue'
import PersonAvatar from '../components/PersonAvatar.vue'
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
  <PageShell title="プール対象外">
    <LoadError v-if="error" :message="error" @retry="load" />
    <SectionCard
      v-if="members"
      title="プール対象外の人"
      :count="`${members.length}名`"
      note="「プールに残さない」を選んだ人と、タレントプールから削除した人です。求人要件シミュレーターの試算には含めません。"
      flush
    >
      <p v-if="members.length === 0" class="px-5 py-4 text-sm text-muted">対象の人はいません。</p>
      <div v-else class="overflow-x-auto">
        <table class="data-table min-w-160">
          <thead>
            <tr><th>氏名</th><th>前回の応募</th><th>時期</th><th>前回の理由</th></tr>
          </thead>
          <tbody>
            <tr v-for="m in members" :key="m.candidateId">
              <td class="whitespace-nowrap">
                <span class="flex items-center gap-3">
                  <PersonAvatar :name="m.name" />
                  <RouterLink :to="`/candidates/${m.candidateId}?from=excluded`" class="link">{{ m.name }}</RouterLink>
                </span>
              </td>
              <td>{{ m.lastJobTitle }}</td>
              <td class="whitespace-nowrap">{{ yearMonth(m.lastDecidedOn) }}</td>
              <td>{{ m.lastReason }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </SectionCard>
  </PageShell>
</template>
