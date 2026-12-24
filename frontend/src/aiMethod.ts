import { computed, ref } from 'vue'
import { getAiInfo, type AiInfo, type AiMethod } from './api/client'

const KEY = 'aiMethod'

export const aiInfo = ref<AiInfo>()
const selected = ref<AiMethod>(localStorage.getItem(KEY) === 'ai' ? 'ai' : 'keyword')

/** 読み取りと判定に使う方法。APIキーがない場合は、常に語句の一致となる。 */
export const aiMethod = computed<AiMethod>({
  get: () => (aiInfo.value?.available ? selected.value : 'keyword'),
  set: (method) => {
    selected.value = method
    localStorage.setItem(KEY, method)
  },
})

let loading: Promise<void> | undefined
/** 取得に失敗した場合は、次に呼ばれたときにやり直す。 */
export function loadAiInfo(): Promise<void> {
  loading ??= getAiInfo().then(
    (info) => void (aiInfo.value = info),
    (e) => {
      loading = undefined
      throw e
    },
  )
  return loading
}

export const methodLabel: Record<AiMethod, string> = { ai: 'AI', keyword: '語句の一致' }

/** 保存された判定が、どの方法によるものか。 */
export const methodOf = (model: string): AiMethod | 'sample' =>
  model === 'mock' ? 'keyword' : model === 'sample' ? 'sample' : 'ai'

export function modelLabel(model: string): string {
  const method = methodOf(model)
  if (method === 'sample') return 'サンプルデータ（あらかじめ用意した判定）'
  return method === 'ai' ? `AI（${model}）` : methodLabel.keyword
}
