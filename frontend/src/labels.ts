import type { ApplicationSource, ApplicationStatus, JobStatus, Verdict } from './api/client'

export const jobStatusLabel: Record<JobStatus, string> = { open: '募集中', closed: '募集終了' }

export const applicationStatusLabel: Record<ApplicationStatus, string> = {
  screening: '書類選考',
  first_interview: '一次面接',
  final_interview: '最終面接',
  offer: '内定',
  pooled: 'タレントプール',
  rejected: '不採用',
}

export const sourceLabel: Record<ApplicationSource, string> = {
  media: '求人媒体',
  agent: 'エージェント',
  referral: 'リファラル',
  rediscovery: '再会',
}

export const verdictLabel: Record<Verdict, string> = { met: '充足', unmet: '不足', unknown: '不明' }

export const MAX_ACTIVE_PER_JOB = 3
