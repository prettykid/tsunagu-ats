<script setup lang="ts">
import { ElAlert, ElButton, ElForm, ElFormItem, ElInput } from 'element-plus'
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
  <ElForm label-position="top" @submit.prevent="submit">
    <ElFormItem label="氏名" required>
      <ElInput v-model="form.name" maxlength="100" />
    </ElFormItem>
    <ElFormItem label="要約">
      <ElInput v-model="form.summary" type="textarea" :rows="2" maxlength="2000" />
    </ElFormItem>
    <ElFormItem label="スキル（1行に1つ）">
      <ElInput v-model="form.skills" type="textarea" :autosize="{ minRows: 2, maxRows: 8 }" />
    </ElFormItem>
    <fieldset v-for="(e, i) in form.experiences" :key="e.key">
      <legend>経歴 {{ i + 1 }}</legend>
      <div class="grid">
        <ElFormItem label="会社名" required><ElInput v-model="e.company" maxlength="100" /></ElFormItem>
        <ElFormItem label="役割"><ElInput v-model="e.role" maxlength="100" /></ElFormItem>
        <ElFormItem label="開始年月"><ElInput v-model="e.startYm" placeholder="2024-04" maxlength="7" /></ElFormItem>
        <ElFormItem label="終了年月（在職中は空欄）">
          <ElInput v-model="e.endYm" placeholder="2024-04" maxlength="7" />
        </ElFormItem>
      </div>
      <ElFormItem label="業務内容">
        <ElInput v-model="e.description" type="textarea" :rows="3" maxlength="2000" />
      </ElFormItem>
      <ElButton size="small" @click="form.experiences.splice(i, 1)">この経歴を削除</ElButton>
    </fieldset>
    <div class="add"><ElButton @click="form.experiences.push(withKey(blank()))">経歴を追加</ElButton></div>
    <ElAlert
      v-if="discardsMatches"
      class="notice"
      type="warning"
      :closable="false"
      title="氏名以外を変更すると、この人の判定結果は破棄され、再照合が必要になります。"
    />
    <ElAlert v-if="error" class="notice" type="error" :closable="false" :title="error" />
    <ElButton type="primary" native-type="submit" :loading="saving">内容を確定</ElButton>
    <ElButton v-if="candidate.confirmed" :disabled="saving" @click="emit('cancel')">キャンセル</ElButton>
  </ElForm>
</template>

<style scoped>
fieldset {
  margin: 0 0 16px;
  padding: 12px 16px 16px;
  border: 1px solid var(--line);
  border-radius: 8px;
}
legend {
  padding: 0 6px;
  font-weight: 700;
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 0 16px;
}
.add {
  margin-bottom: 16px;
}
.notice {
  margin-bottom: 16px;
}
</style>
