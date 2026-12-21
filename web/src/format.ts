import type { Application, WorkModel } from './api'

export const workModelLabels: Record<WorkModel, string> = {
  remote: 'Remoto',
  hybrid: 'Híbrido',
  onsite: 'Presencial',
}

// "2026-12-17" -> "17/12/2026", sem passar por fuso horário.
export function formatDate(iso?: string): string {
  if (!iso) return ''
  const [y, m, d] = iso.slice(0, 10).split('-')
  return `${d}/${m}/${y}`
}

export function formatDateTime(iso: string): string {
  return new Date(iso).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
}

export function formatSalary(app: Application): string {
  const { salary_min: min, salary_max: max, currency } = app
  if (min == null && max == null) return ''
  const fmt = (v: number) =>
    new Intl.NumberFormat('pt-BR', {
      style: currency ? 'currency' : 'decimal',
      currency: currency || undefined,
      maximumFractionDigits: 0,
    }).format(v)
  if (min != null && max != null) return `${fmt(min)} – ${fmt(max)}`
  return min != null ? `a partir de ${fmt(min)}` : `até ${fmt(max!)}`
}

// Dias desde a última atualização, para destacar processos parados.
export function daysSince(iso: string): number {
  return Math.floor((Date.now() - new Date(iso).getTime()) / 86_400_000)
}
