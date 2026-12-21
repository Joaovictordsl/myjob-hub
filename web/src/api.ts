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
}
