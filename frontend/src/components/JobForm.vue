<script setup lang="ts">
import { ElAlert, ElButton, ElForm, ElFormItem, ElInput } from 'element-plus'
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
    <ElAlert v-if="error" class="notice" type="error" :closable="false" :title="error" />
    <ElButton type="primary" native-type="submit" :loading="saving">登録する</ElButton>
    <p class="muted hint">要件は必須と歓迎を合わせて6件までです。登録後は職種名、仕事内容、要件の文章を変更できません。</p>
  </ElForm>
</template>

<style scoped>
.notice {
  margin-bottom: 16px;
}
.hint {
  margin-top: 8px;
  font-size: 14px;
}
</style>
