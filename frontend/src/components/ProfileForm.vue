<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { confirmCandidate, type CandidateDetail, type Experience, type Profile } from '../api/client'

const props = defineProps<{ candidate: CandidateDetail }>()
const emit = defineEmits<{ saved: [candidate: CandidateDetail]; cancel: [] }>()

const blank = (): Experience => ({ company: '', role: '', startYm: '', endYm: '', description: '' })
let nextKey = 0
const withKey = (e: Experience) => ({ key: nextKey++, ...e })

const form = reactive({
  name: props.candidate.name,
  summary: props.candidate.summary,
  skills: props.candidate.skills.join('\n'),
  experiences: props.candidate.experiences.map(withKey),
})
const error = ref('')
const saving = ref(false)

const profile = computed<Profile>(() => ({
  name: form.name.trim(),
  summary: form.summary.trim(),
  skills: form.skills.split('\n').map((s) => s.trim()).filter(Boolean),
  experiences: form.experiences.map((e) => ({
    company: e.company.trim(),
    role: e.role.trim(),
    startYm: e.startYm.trim(),
    endYm: e.endYm.trim(),
    description: e.description.trim(),
  })),
}))
/** 氏名以外を変えると、保存済みの判定が破棄される。 */
const discardsMatches = computed(() => {
  const key = (p: Profile) =>
    JSON.stringify([
      p.summary,
      [...p.skills].sort(),
      p.experiences.map((e) => [e.company, e.role, e.startYm, e.endYm, e.description]),
    ])
  return key(profile.value) !== key(props.candidate)
})

async function submit() {
  error.value = ''
  saving.value = true
  try {
    emit('saved', await confirmCandidate(props.candidate.id, profile.value))
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <form class="flex flex-col gap-4" @submit.prevent="submit">
    <UFormField label="氏名" required><UInput v-model="form.name" :maxlength="100" class="w-full" /></UFormField>
    <UFormField label="要約"><UTextarea v-model="form.summary" :rows="2" :maxlength="2000" class="w-full" /></UFormField>
    <UFormField label="スキル（1行に1つ）">
      <UTextarea v-model="form.skills" :rows="2" :maxrows="8" autoresize class="w-full" />
    </UFormField>
    <fieldset v-for="(e, i) in form.experiences" :key="e.key" class="flex flex-col gap-3 rounded-lg border border-default p-4">
      <legend class="px-1.5 text-sm font-semibold">経歴 {{ i + 1 }}</legend>
      <div class="grid gap-3 sm:grid-cols-2">
        <UFormField label="会社名" required><UInput v-model="e.company" :maxlength="100" class="w-full" /></UFormField>
        <UFormField label="役割"><UInput v-model="e.role" :maxlength="100" class="w-full" /></UFormField>
        <UFormField label="開始年月"><UInput v-model="e.startYm" placeholder="2024-04" :maxlength="7" class="w-full" /></UFormField>
        <UFormField label="終了年月（在職中は空欄）"><UInput v-model="e.endYm" placeholder="2024-04" :maxlength="7" class="w-full" /></UFormField>
      </div>
      <UFormField label="業務内容"><UTextarea v-model="e.description" :rows="3" :maxlength="2000" class="w-full" /></UFormField>
      <UButton color="neutral" variant="ghost" size="sm" icon="i-lucide-trash-2" class="self-start" @click="form.experiences.splice(i, 1)">
        この経歴を削除
      </UButton>
    </fieldset>
    <UButton color="neutral" variant="outline" icon="i-lucide-plus" class="self-start" @click="form.experiences.push(withKey(blank()))">
      経歴を追加
    </UButton>
    <UAlert v-if="discardsMatches" color="warning" variant="subtle" title="氏名以外を変更すると、この人の判定結果は破棄され、再照合が必要になります。" />
    <UAlert v-if="error" color="error" variant="subtle" :title="error" />
    <div class="flex gap-2">
      <UButton type="submit" :loading="saving">内容を確定</UButton>
      <UButton v-if="candidate.confirmed" color="neutral" variant="outline" :disabled="saving" @click="emit('cancel')">キャンセル</UButton>
    </div>
  </form>
</template>
