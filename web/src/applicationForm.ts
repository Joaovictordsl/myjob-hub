// Conversão entre o formulário de vaga e o JSON da API.
import type { Application, CreateApplication, StatusValue, WorkModel } from './api'

export interface FormValues {
  company: string
  role: string
  status: StatusValue
  job_url: string
  location: string
  work_model: '' | WorkModel
  salary_min: string
  salary_max: string
  currency: string
  source: string
  notes: string
  applied_at: string
}

export function valuesFrom(app?: Application): FormValues {
  return {
    company: app?.company?.name ?? '',
    role: app?.role ?? '',
    status: app?.status ?? 'interest',
    job_url: app?.job_url ?? '',
    location: app?.location ?? '',
    work_model: app?.work_model ?? '',
    salary_min: app?.salary_min?.toString() ?? '',
    salary_max: app?.salary_max?.toString() ?? '',
    currency: app?.currency ?? 'BRL',
    source: app?.source ?? '',
    notes: app?.notes ?? '',
    applied_at: app?.applied_at ?? '',
  }
}

// Converte o formulário no JSON da API, sem mandar campos vazios.
export function toPayload(v: FormValues): CreateApplication {
  const opt = (s: string) => (s.trim() === '' ? undefined : s.trim())
  const num = (s: string) => (s.trim() === '' ? undefined : Number(s))
  const hasSalary = v.salary_min.trim() !== '' || v.salary_max.trim() !== ''
  return {
    company: v.company.trim(),
    role: v.role.trim(),
    status: v.status,
    job_url: opt(v.job_url),
    location: opt(v.location),
    work_model: v.work_model || undefined,
    salary_min: num(v.salary_min),
    salary_max: num(v.salary_max),
    currency: hasSalary ? opt(v.currency) : undefined,
    source: opt(v.source),
    notes: opt(v.notes),
    applied_at: opt(v.applied_at),
  }
}
