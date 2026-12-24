export interface Summary {
  jobs: number
  candidates: number
  inProgress: number
  offered: number
  talentPool: number
  excluded: number
  demoMode: boolean
}

export type JobStatus = 'open' | 'closed'
export type RequirementKind = 'must' | 'want'
export type ApplicationStatus = 'screening' | 'first_interview' | 'final_interview' | 'offer' | 'pooled' | 'rejected'
export type ApplicationSource = 'media' | 'agent' | 'referral' | 'rediscovery'

export interface Requirement {
  id: number
  kind: RequirementKind
  text: string
}

export interface Job {
  id: number
  title: string
  description: string
  status: JobStatus
  activeCount: number
  requirements: Requirement[]
}

/** 応募ごとの結果とは別に、その人が今どこにいるかを表す。 */
export interface Current {
  status: ApplicationStatus | 'pool' | 'none'
  jobTitle: string
}

export interface JobApplicant {
  candidateId: number
  name: string
  status: ApplicationStatus
  source: ApplicationSource
  mustMet: number | null
  current: Current
}

export interface JobDetail extends Job {
  applicants: JobApplicant[]
}

export interface JobInput {
  title: string
  description: string
  requirements: { kind: RequirementKind; text: string }[]
}

async function request<T>(path: string, method = 'GET', data?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, {
      method,
      ...(data !== undefined
        ? { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(data) }
        : {}),
    })
  } catch {
    throw new Error('サーバーに接続できません。')
  }
  if (res.status === 204) return undefined as T
  const body = await res.json().catch(() => null)
  if (!res.ok || body === null) {
    throw new Error(body?.error?.message ?? 'サーバーでエラーが発生しました。')
  }
  return body as T
}

export const getSummary = () => request<Summary>('/summary')
export const resetDemo = () => request<Summary>('/demo/reset', 'POST')

export const listJobs = () => request<{ jobs: Job[]; limit: number }>('/jobs')
export const getJob = (id: number) => request<JobDetail>(`/jobs/${id}`)
export const createJob = (input: JobInput) => request<JobDetail>('/jobs', 'POST', input)
export const setJobStatus = (id: number, status: JobStatus) => request<JobDetail>(`/jobs/${id}`, 'PATCH', { status })
export const setMustRequirements = (id: number, mustRequirementIds: number[]) =>
  request<JobDetail>(`/jobs/${id}/must-requirements`, 'PUT', { mustRequirementIds })

export type Verdict = 'met' | 'unmet' | 'unknown'

export interface SimulationCount {
  matched: number
  needsCheck: number
  excluded: number
}

export interface PoolMember {
  candidateId: number
  name: string
  lastJobTitle: string
  lastDecidedOn: string
  lastReason: string
}

export interface SimulationCandidate extends PoolMember {
  model: string
  items: { requirementId: number; verdict: Verdict; evidence: string }[]
  category: 'matched' | 'needs_check'
  isNew: boolean
}

export interface Simulation {
  current: SimulationCount
  simulated: SimulationCount
  unevaluated: PoolMember[]
  requirements: { requirementId: number; must: boolean; matchedIfRelaxed: number | null; largest: boolean }[]
  candidates: SimulationCandidate[]
}

export const simulate = (jobId: number, mustRequirementIds: number[]) =>
  request<Simulation>(`/jobs/${jobId}/simulate`, 'POST', { mustRequirementIds })
export const addToSelection = (jobId: number, candidateId: number) =>
  request<JobDetail>(`/jobs/${jobId}/applications`, 'POST', { candidateId })

export interface ApplicationRow {
  applicationId: number
  candidateId: number
  name: string
  confirmed: boolean
  jobTitle: string
  status: ApplicationStatus
  source: ApplicationSource
  mustMet: number | null
  mustTotal: number
}

export interface Experience {
  company: string
  role: string
  startYm: string
  endYm: string
  description: string
}

export interface Profile {
  name: string
  summary: string
  skills: string[]
  experiences: Experience[]
}

export interface MatchItem {
  requirementId: number
  kind: RequirementKind
  text: string
  verdict: Verdict
  evidence: string
}

export interface Application {
  id: number
  jobId: number
  jobTitle: string
  status: ApplicationStatus
  source: ApplicationSource
  reason: string
  decidedOn: string
  /** 判定に使ったモデル。判定がなければ空 */
  model: string
  items: MatchItem[]
}

export interface CandidateDetail extends Profile {
  id: number
  confirmed: boolean
  current: Current
  totalMonths: number
  applications: Application[]
  /** 未確定の場合だけ、氏名が同じ登録済みの人が入る。 */
  sameNames: SameName[]
}

export interface SameName extends PoolMember {
  current: Current
}

export type AiMethod = 'ai' | 'recorded' | 'keyword'

export interface AiInfo {
  model: string
  /** APIキーが設定されていて、AIを使えるか */
  available: boolean
  /** 保存済みのAIの結果があるか */
  recorded: boolean
  recordedModel: string
  samples: { file: string; label: string; note: string }[]
}

export const listApplications = () => request<{ applications: ApplicationRow[] }>('/candidates')
export const getCandidate = (id: number) => request<CandidateDetail>(`/candidates/${id}`)
export const confirmCandidate = (id: number, profile: Profile) =>
  request<CandidateDetail>(`/candidates/${id}`, 'PUT', profile)
export const changeStatus = (applicationId: number, status: ApplicationStatus, reason = '') =>
  request<CandidateDetail>(`/applications/${applicationId}`, 'PATCH', { status, reason })
export const listPool = () => request<{ members: PoolMember[]; limit: number }>('/talent-pool')
export const listExcluded = () => request<{ members: PoolMember[] }>('/excluded')
export const removeFromPool = (candidateId: number) => request<void>(`/talent-pool/${candidateId}`, 'DELETE')

export const getAiInfo = () => request<AiInfo>('/ai')
export const registerCandidate = (jobId: number, source: ApplicationSource, sample: string, method: AiMethod) =>
  request<CandidateDetail>('/candidates', 'POST', { jobId, source, sample, method })
export const mergeCandidate = (id: number, intoCandidateId: number) =>
  request<CandidateDetail>(`/candidates/${id}/merge`, 'POST', { intoCandidateId })
export const matchCandidate = (jobId: number, candidateId: number, method: AiMethod) =>
  request<{ items: MatchItem[] }>(`/jobs/${jobId}/match`, 'POST', { candidateId, method })
