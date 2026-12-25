<script setup lang="ts">
import PageShell from '../components/PageShell.vue'
import SectionCard from '../components/SectionCard.vue'
import LoadError from '../components/LoadError.vue'
import PersonAvatar from '../components/PersonAvatar.vue'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { listApplications, type ApplicationRow } from '../api/client'
import { applicationStatusLabel, sourceLabel } from '../labels'

const rows = ref<ApplicationRow[]>()
const error = ref('')
const router = useRouter()
/** 内定は選考中と分けて表示する。 */
const lists = computed(() => [
  { title: '選考中', empty: '選考中の応募はありません。', rows: rows.value?.filter((a) => a.status !== 'offer') ?? [] },
  { title: '内定', empty: '内定の応募はありません。', rows: rows.value?.filter((a) => a.status === 'offer') ?? [] },
])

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
  <PageShell title="応募者一覧">
    <template #actions>
      <UButton icon="i-lucide-user-plus" @click="router.push('/applicants/new')">応募者を登録</UButton>
    </template>
    <LoadError v-if="error" :message="error" @retry="load" />
    <template v-if="rows">
      <SectionCard v-for="l in lists" :key="l.title" :title="l.title" :count="`${l.rows.length}件`" flush>
        <p v-if="l.rows.length === 0" class="px-5 py-4 text-sm text-muted">{{ l.empty }}</p>
        <div v-else class="overflow-x-auto">
          <table class="data-table min-w-170">
            <thead>
              <tr><th>氏名</th><th>応募求人</th><th>応募経路</th><th>必須要件</th><th>選考状況</th></tr>
            </thead>
            <tbody>
              <tr v-for="a in l.rows" :key="a.applicationId">
                <td class="whitespace-nowrap">
                  <span class="flex items-center gap-3">
                    <PersonAvatar :name="a.name" />
                    <RouterLink :to="`/candidates/${a.candidateId}`" class="link">{{ a.name }}</RouterLink>
                    <UBadge v-if="!a.confirmed" color="warning" variant="subtle">未確認</UBadge>
                  </span>
                </td>
                <td>{{ a.jobTitle }}</td>
                <td>{{ sourceLabel[a.source] }}</td>
                <td>
                  <template v-if="a.mustMet !== null">{{ a.mustTotal }}件中 {{ a.mustMet }}件を充足</template>
                  <span v-else class="text-muted">判定待ち</span>
                </td>
                <td>
                  <UBadge :color="a.status === 'offer' ? 'success' : 'primary'" variant="subtle">
                    {{ applicationStatusLabel[a.status] }}
                  </UBadge>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </SectionCard>
      <p class="text-sm text-muted">選考が終了した応募は、各求人の詳細に表示します。</p>
    </template>
  </PageShell>
</template>
