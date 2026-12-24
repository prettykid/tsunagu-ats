import { ElMessage, ElMessageBox } from 'element-plus'
import { deleteJob, type Job } from '../api/client'

/** 確認のうえ求人を削除する。削除した場合だけ true を返す。 */
export async function confirmDeleteJob(job: Job): Promise<boolean> {
  try {
    await ElMessageBox.confirm(
      '求人は一覧から消えます。選考中の応募者はタレントプールに移ります。',
      `「${job.title}」を削除しますか？`,
      { confirmButtonText: '削除する', cancelButtonText: 'キャンセル', confirmButtonClass: 'el-button--danger', type: 'warning' },
    )
  } catch {
    return false
  }
  try {
    await deleteJob(job.id)
    ElMessage.success('求人を削除しました。')
    return true
  } catch (e) {
    ElMessage.error((e as Error).message)
    return false
  }
}
