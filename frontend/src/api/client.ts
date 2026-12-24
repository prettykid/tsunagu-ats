export interface Summary {
  jobs: number
  candidates: number
  inProgress: number
  talentPool: number
  demoMode: boolean
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, init)
  } catch {
    throw new Error('サーバーに接続できません。')
  }
  const body = await res.json().catch(() => null)
  if (!res.ok || body === null) {
    throw new Error(body?.error?.message ?? 'サーバーでエラーが発生しました。')
  }
  return body as T
}

export const getSummary = () => request<Summary>('/summary')
export const resetDemo = () => request<Summary>('/demo/reset', { method: 'POST' })
