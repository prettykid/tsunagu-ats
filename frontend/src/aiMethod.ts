import { computed, ref } from 'vue'
import { getAiInfo, type AiInfo, type AiMethod } from './api/client'

const KEY = 'aiMethod'

export const aiInfo = ref<AiInfo>()
const saved = localStorage.getItem(KEY)
const selected = ref<AiMethod>(saved === 'ai' || saved === 'recorded' ? saved : 'keyword')

const usable = (method: AiMethod) =>
  method === 'keyword' || (method === 'ai' ? aiInfo.value?.available : aiInfo.value?.recorded) === true

/** 読み取りと判定に使う方法。選択した方法を使えない場合は、語句の一致となる。 */
export const aiMethod = computed<AiMethod>({
  get: () => (usable(selected.value) ? selected.value : 'keyword'),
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

export const methodLabel: Record<AiMethod, string> = { ai: 'AI', recorded: '保存済みのAIの結果', keyword: '語句の一致' }

/** 判定が、どの方法によるものか。 */
export function methodOf(model: string): AiMethod | 'sample' {
  if (model === 'mock') return 'keyword'
  if (model === 'sample') return 'sample'
  return model.startsWith('recorded:') ? 'recorded' : 'ai'
}

export function modelLabel(model: string): string {
  switch (methodOf(model)) {
    case 'sample':
      return 'サンプルデータ（あらかじめ用意した判定）'
    case 'keyword':
      return methodLabel.keyword
    case 'recorded':
      return `${methodLabel.recorded}（${model.replace('recorded:', '')}）`
    default:
      return `AI（${model}）`
  }
}
