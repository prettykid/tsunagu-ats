import type { ApplicationSource, ApplicationStatus, Current, JobStatus, Verdict } from './api/client'

export const jobStatusLabel: Record<JobStatus, string> = { open: '募集中', closed: '募集終了' }

export const applicationStatusLabel: Record<ApplicationStatus, string> = {
  screening: '書類選考',
  first_interview: '一次面接',
  final_interview: '最終面接',
  offer: '内定',
  pooled: '選考終了',
  rejected: '選考終了',
}

export const isFinished = (status: ApplicationStatus) => status === 'pooled' || status === 'rejected'

/** その人の現在の状況。応募の結果（選考終了など）とは別に表示する。 */
export function currentLabel({ status, jobTitle }: Current): string {
  if (status === 'pool') return 'タレントプール'
  if (status === 'none') return 'プール対象外'
  return `「${jobTitle}」で${applicationStatusLabel[status]}`
}

export const sourceLabel: Record<ApplicationSource, string> = {
  media: '求人媒体',
  agent: 'エージェント',
  referral: 'リファラル',
  rediscovery: 'タレントプールから再会',
}

export const verdictLabel: Record<Verdict, string> = { met: '充足', unmet: '不足', unknown: '不明' }

export const MAX_ACTIVE_PER_JOB = 3

/** 2024-04 または 2024-04-01 を 2024/04 と表示する。 */
export const yearMonth = (date: string) => date.slice(0, 7).replace('-', '/')

export const periodLabel = (startYm: string, endYm: string) =>
  `${startYm ? yearMonth(startYm) : '不明'} 〜 ${endYm ? yearMonth(endYm) : '現在'}`

export function duration(months: number): string {
  const years = Math.floor(months / 12)
  const rest = months % 12
  return [years ? `${years}年` : '', rest || !years ? `${rest}か月` : ''].join('')
}
