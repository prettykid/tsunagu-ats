<script setup lang="ts">
import { ElDialog, ElMessage } from 'element-plus'
import type { Job, JobDetail } from '../api/client'
import JobForm from './JobForm.vue'

const job = defineModel<Job>()
const emit = defineEmits<{ saved: [job: JobDetail] }>()

function onSaved(saved: JobDetail) {
  job.value = undefined
  ElMessage.success('求人を保存しました。')
  emit('saved', saved)
}
</script>

<template>
  <ElDialog
    :model-value="job !== undefined"
    title="求人を編集"
    width="min(640px, 92vw)"
    destroy-on-close
    @update:model-value="job = undefined"
  >
    <JobForm v-if="job" :key="job.id" :job="job" @saved="onSaved" />
  </ElDialog>
</template>
