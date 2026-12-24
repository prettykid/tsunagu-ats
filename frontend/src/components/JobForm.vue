<script setup lang="ts">
import { ElAlert, ElButton, ElForm, ElFormItem, ElInput, ElRadio, ElRadioGroup } from 'element-plus'
import { computed, reactive, ref } from 'vue'
import { createJob, updateJob, type Job, type JobDetail, type JobInput, type RequirementKind } from '../api/client'

const props = defineProps<{ job?: Job; disabled?: boolean }>()
const emit = defineEmits<{ saved: [job: JobDetail] }>()

const textOf = (kind: RequirementKind) =>
  props.job?.requirements.filter((r) => r.kind === kind).map((r) => r.text).join('\n') ?? ''

const initial = () => ({
  title: props.job?.title ?? '',
  description: props.job?.description ?? '',
  status: props.job?.status ?? ('open' as const),
  must: textOf('must'),
  want: textOf('want'),
})
const form = reactive(initial())
const error = ref('')
const saving = ref(false)

const lines = (text: string) => text.split('\n').map((s) => s.trim()).filter(Boolean)
const requirements = computed<JobInput['requirements']>(() => [
  ...lines(form.must).map((text) => ({ kind: 'must' as const, text })),
  ...lines(form.want).map((text) => ({ kind: 'want' as const, text })),
])
/** 新しい文章の要件があると、保存済みの判定が破棄される。 */
const discardsMatches = computed(() => {
  const saved = new Set(props.job?.requirements.map((r) => r.text))
  return props.job !== undefined && requirements.value.some((r) => !saved.has(r.text))
})

async function submit() {
  error.value = ''
  saving.value = true
  try {
    const input: JobInput = {
      title: form.title,
      description: form.description,
      status: form.status,
      requirements: requirements.value,
    }
    const saved = props.job ? await updateJob(props.job.id, input) : await createJob(input)
    if (!props.job) Object.assign(form, initial())
    emit('saved', saved)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <ElForm label-position="top" :disabled="disabled" @submit.prevent="submit">
    <ElFormItem label="職種名" required>
      <ElInput v-model="form.title" maxlength="100" />
    </ElFormItem>
    <ElFormItem label="仕事内容">
      <ElInput v-model="form.description" type="textarea" :rows="2" maxlength="2000" />
    </ElFormItem>
    <ElFormItem label="必須要件（1行に1つ）" required>
      <ElInput v-model="form.must" type="textarea" :rows="3" />
    </ElFormItem>
    <ElFormItem label="歓迎要件（1行に1つ）">
      <ElInput v-model="form.want" type="textarea" :rows="2" />
    </ElFormItem>
    <ElFormItem v-if="job" label="募集状況">
      <ElRadioGroup v-model="form.status">
        <ElRadio value="open">募集中</ElRadio>
        <ElRadio value="closed">募集終了</ElRadio>
      </ElRadioGroup>
    </ElFormItem>
    <ElAlert
      v-if="discardsMatches"
      class="notice"
      type="warning"
      :closable="false"
      title="要件の文章を変更・追加すると、この求人の判定結果は破棄され、再照合が必要になります。"
    />
    <ElAlert v-if="error" class="notice" type="error" :closable="false" :title="error" />
    <ElButton type="primary" native-type="submit" :loading="saving">{{ job ? '保存する' : '登録する' }}</ElButton>
    <span class="muted hint">要件は必須と歓迎を合わせて6件まで</span>
  </ElForm>
</template>

<style scoped>
.notice {
  margin-bottom: 16px;
}
.hint {
  margin-left: 12px;
  font-size: 14px;
}
</style>
