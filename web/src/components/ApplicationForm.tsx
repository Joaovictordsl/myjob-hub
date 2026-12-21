import { useState, type FormEvent } from 'react'
import type { Application, StatusInfo, StatusValue } from '../api'
import { valuesFrom, type FormValues } from '../applicationForm'
import { workModelLabels } from '../format'

interface Props {
  statuses: StatusInfo[]
  initial?: Application
  submitLabel: string
  showStatus?: boolean
  onSubmit: (values: FormValues) => Promise<void>
  onCancel: () => void
}

export function ApplicationForm({ statuses, initial, submitLabel, showStatus = true, onSubmit, onCancel }: Props) {
  const [values, setValues] = useState<FormValues>(() => valuesFrom(initial))
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  const set = <K extends keyof FormValues>(key: K, value: FormValues[K]) =>
    setValues((v) => ({ ...v, [key]: value }))

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setSaving(true)
    setError(null)
    try {
      await onSubmit(values)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Erro ao salvar')
    } finally {
      setSaving(false)
    }
  }

  return (
    <form className="form" onSubmit={handleSubmit}>
      <div className="grid">
        <label>
          Empresa *
          <input required autoFocus value={values.company} onChange={(e) => set('company', e.target.value)} />
        </label>
        <label>
          Cargo *
          <input required value={values.role} onChange={(e) => set('role', e.target.value)} />
        </label>
        {showStatus && (
          <label>
            Fase
            <select value={values.status} onChange={(e) => set('status', e.target.value as StatusValue)}>
              {statuses.map((s) => (
                <option key={s.value} value={s.value}>
                  {s.label}
                </option>
              ))}
            </select>
          </label>
        )}
        <label>
          Data da candidatura
          <input type="date" value={values.applied_at} onChange={(e) => set('applied_at', e.target.value)} />
        </label>
        <label className="span-2">
          Link da vaga
          <input
            type="url"
            placeholder="https://"
            value={values.job_url}
            onChange={(e) => set('job_url', e.target.value)}
          />
        </label>
        <label>
          Local
          <input value={values.location} onChange={(e) => set('location', e.target.value)} />
        </label>
        <label>
          Modelo
          <select value={values.work_model} onChange={(e) => set('work_model', e.target.value as FormValues['work_model'])}>
            <option value="">—</option>
            {Object.entries(workModelLabels).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </label>
        <label>
          Salário mínimo
          <input type="number" min={0} value={values.salary_min} onChange={(e) => set('salary_min', e.target.value)} />
        </label>
        <label>
          Salário máximo
          <input type="number" min={0} value={values.salary_max} onChange={(e) => set('salary_max', e.target.value)} />
        </label>
        <label>
          Moeda
          <input maxLength={3} value={values.currency} onChange={(e) => set('currency', e.target.value.toUpperCase())} />
        </label>
        <label>
          Origem
          <input placeholder="LinkedIn, indicação..." value={values.source} onChange={(e) => set('source', e.target.value)} />
        </label>
        <label className="span-2">
          Anotações
          <textarea rows={4} value={values.notes} onChange={(e) => set('notes', e.target.value)} />
        </label>
      </div>
      {error && <p className="error">{error}</p>}
      <div className="actions">
        <button type="button" className="btn-ghost" onClick={onCancel}>
          Cancelar
        </button>
        <button type="submit" className="btn-primary" disabled={saving}>
          {saving ? 'Salvando...' : submitLabel}
        </button>
      </div>
    </form>
  )
}
