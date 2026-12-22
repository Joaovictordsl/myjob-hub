// Cliente da API em Go. Os tipos espelham o JSON do backend.

export type StatusValue =
  | 'interest'
  | 'applied'
  | 'screening'
  | 'interview'
  | 'technical_test'
  | 'offer'
  | 'rejected'
  | 'withdrawn'

export type WorkModel = 'remote' | 'hybrid' | 'onsite'

export interface StatusInfo {
  value: StatusValue
  label: string
  final: boolean
}

export interface Company {
  id: number
  name: string
}

export interface Application {
  id: number
  company?: Company
  role: string
  job_url?: string
  location?: string
  work_model?: WorkModel
  salary_min?: number
  salary_max?: number
  currency?: string
  source?: string
  notes?: string
  description?: string
  status: StatusValue
  applied_at?: string
  created_at: string
  updated_at: string
}

export interface HistoryEntry {
  id: number
  from_status: StatusValue | null
  to_status: StatusValue
  note?: string
  changed_at: string
}

// Campos editáveis, como a API recebe.
export interface ApplicationFields {
  role?: string
  job_url?: string
  location?: string
  work_model?: WorkModel
  salary_min?: number
  salary_max?: number
  currency?: string
  source?: string
  notes?: string
  description?: string
  applied_at?: string
}

export interface CreateApplication extends ApplicationFields {
  company: string
  role: string
  status?: StatusValue
}

export interface UpdateApplication extends ApplicationFields {
  company?: string
}

export type Track = 'go' | 'devops'

export const trackLabels: Record<Track, string> = { go: 'Go', devops: 'DevOps' }

export interface ResumeInput {
  title: string
  track: Track
  language: 'pt' | 'en'
  content: string
}

export interface Resume extends ResumeInput {
  id: number
  updated_at: string
}

export interface FitItem {
  requirement: string
  level: 'match' | 'gap' | 'miss'
  required?: boolean
  evidence: string
}

export interface Fit {
  score: number // 0 a 100
  items: FitItem[]
}

export interface TailoredResume {
  id: number
  application_id: number
  base_resume_id?: number
  track: Track
  status: 'pending' | 'ready'
  job_description?: string
  content?: string
  notes?: string
  fit?: Fit
  created_at: string
}

// Ocupa o lugar do e-mail nos currículos até o usuário preenchê-lo.
export const EMAIL_PLACEHOLDER = 'SEU_EMAIL'

export interface Question {
  id: string
  label: string
  required?: boolean
  options?: string[]
  sensitive?: boolean
  answer?: string
}

export interface Submission {
  application_id: number
  tailored_resume_id?: number
  status: 'draft' | 'requested' | 'needs_input' | 'submitted'
  questions: Question[]
  note?: string
}

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!res.ok) {
    const data = await res.json().catch(() => null)
    throw new ApiError(res.status, data?.error ?? `Erro ${res.status}`)
  }
  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

export const api = {
  statuses: () => request<StatusInfo[]>('GET', '/api/statuses'),
  list: () => request<Application[]>('GET', '/api/applications'),
  get: (id: number) => request<Application>('GET', `/api/applications/${id}`),
  create: (input: CreateApplication) => request<Application>('POST', '/api/applications', input),
  update: (id: number, input: UpdateApplication) =>
    request<Application>('PATCH', `/api/applications/${id}`, input),
  remove: (id: number) => request<void>('DELETE', `/api/applications/${id}`),
  changeStatus: (id: number, status: StatusValue, note?: string) =>
    request<Application>('POST', `/api/applications/${id}/status`, { status, note: note ?? '' }),
  history: (id: number) => request<HistoryEntry[]>('GET', `/api/applications/${id}/history`),

  resumes: () => request<Resume[]>('GET', '/api/resumes'),
  createResume: (input: ResumeInput) => request<Resume>('POST', '/api/resumes', input),
  updateResume: (id: number, input: ResumeInput) => request<Resume>('PUT', `/api/resumes/${id}`, input),
  removeResume: (id: number) => request<void>('DELETE', `/api/resumes/${id}`),

  tailoredResumes: () => request<TailoredResume[]>('GET', '/api/tailored-resumes'),
  requestResume: (applicationId: number, input: { track: Track; job_description: string }) =>
    request<TailoredResume>('POST', `/api/applications/${applicationId}/tailored-resumes`, input),
  editTailored: (id: number, content: string) =>
    request<TailoredResume>('PATCH', `/api/tailored-resumes/${id}`, { content }),
  removeTailored: (id: number) => request<void>('DELETE', `/api/tailored-resumes/${id}`),

  submissions: () => request<Submission[]>('GET', '/api/submissions'),
  requestSubmission: (applicationId: number, input: { tailored_resume_id: number; answers: Record<string, string> }) =>
    request<Submission>('POST', `/api/applications/${applicationId}/submission`, input),
  cancelSubmission: (applicationId: number) =>
    request<void>('DELETE', `/api/applications/${applicationId}/submission`),
}
