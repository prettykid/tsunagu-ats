export interface Summary {
  jobs: number
  candidates: number
  inProgress: number
  talentPool: number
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

export interface JobApplicant {
  candidateId: number
  name: string
  status: ApplicationStatus
  source: ApplicationSource
  mustMet: number | null
}

export interface JobDetail extends Job {
  applicants: JobApplicant[]
}

export interface JobInput {
  title: string
  description: string
  status: JobStatus
  requirements: { kind: RequirementKind; text: string }[]
}

async function request<T>(path: string, method = 'GET', data?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, {
      method,
      ...(data === undefined ? {} : { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(data) }),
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
export const updateJob = (id: number, input: JobInput) => request<JobDetail>(`/jobs/${id}`, 'PUT', input)
export const deleteJob = (id: number) => request<void>(`/jobs/${id}`, 'DELETE')

export type Verdict = 'met' | 'unmet' | 'unknown'

export interface SimulationCount {
  matched: number
  needsCheck: number
  excluded: number
}

export interface SimulationCandidate {
  candidateId: number
  name: string
  lastJobTitle: string
  lastDecidedOn: string
  lastReason: string
  items: { requirementId: number; verdict: Verdict; evidence: string }[]
  category: 'matched' | 'needs_check'
  isNew: boolean
}

export interface Simulation {
  current: SimulationCount
  simulated: SimulationCount
  unevaluated: number
  requirements: { requirementId: number; must: boolean; matchedIfRelaxed: number | null; largest: boolean }[]
  candidates: SimulationCandidate[]
}

export const simulate = (jobId: number, mustRequirementIds: number[]) =>
  request<Simulation>(`/jobs/${jobId}/simulate`, 'POST', { mustRequirementIds })
export const addToSelection = (jobId: number, candidateId: number) =>
  request<JobDetail>(`/jobs/${jobId}/applications`, 'POST', { candidateId })
