<script setup lang="ts">
import { reactive, ref } from 'vue'
import { createJob, type JobDetail, type RequirementKind } from '../api/client'

defineProps<{ disabled?: boolean }>()
const emit = defineEmits<{ saved: [job: JobDetail] }>()

const initial = () => ({ title: '', description: '', must: '', want: '' })
const form = reactive(initial())
const error = ref('')
const saving = ref(false)

const requirements = (kind: RequirementKind) =>
  form[kind].split('\n').map((s) => s.trim()).filter(Boolean).map((text) => ({ kind, text }))

async function submit() {
  error.value = ''
  saving.value = true
  try {
    const saved = await createJob({
      title: form.title,
      description: form.description,
      requirements: [...requirements('must'), ...requirements('want')],
    })
    Object.assign(form, initial())
    emit('saved', saved)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <form class="flex flex-col gap-4" @submit.prevent="submit">
    <UFormField label="職種名" required>
      <UInput v-model="form.title" :maxlength="100" :disabled="disabled" class="w-full" />
    </UFormField>
    <UFormField label="仕事内容">
      <UTextarea v-model="form.description" :rows="2" :maxlength="2000" :disabled="disabled" class="w-full" />
    </UFormField>
    <UFormField label="必須要件（1行に1つ）" required>
      <UTextarea v-model="form.must" :rows="3" :disabled="disabled" class="w-full" />
    </UFormField>
    <UFormField label="歓迎要件（1行に1つ）">
      <UTextarea v-model="form.want" :rows="2" :disabled="disabled" class="w-full" />
    </UFormField>
    <UAlert v-if="error" color="error" variant="subtle" :title="error" />
    <UButton type="submit" class="self-start" icon="i-lucide-plus" :loading="saving" :disabled="disabled">登録する</UButton>
    <p class="text-sm text-muted">要件は必須と歓迎を合わせて6件までです。登録後は職種名、仕事内容、要件の文章を変更できません。</p>
  </form>
</template>
