import { shallowRef } from 'vue'

export interface ConfirmOptions {
  title: string
  message: string
  confirmLabel: string
  danger?: boolean
}

export const pending = shallowRef<ConfirmOptions & { resolve: (ok: boolean) => void }>()

/** 確認画面を表示し、実行が選ばれた場合に true を返す。 */
export const confirm = (options: ConfirmOptions) =>
  new Promise<boolean>((resolve) => (pending.value = { ...options, resolve }))

export function answer(ok: boolean) {
  pending.value?.resolve(ok)
  pending.value = undefined
}
