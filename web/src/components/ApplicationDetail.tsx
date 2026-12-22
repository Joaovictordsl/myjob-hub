import { useEffect, useState } from 'react'
import { api, type Application, type HistoryEntry, type StatusInfo, type StatusValue } from '../api'
import { formatDate, formatDateTime, formatSalary, workModelLabels } from '../format'
import { ApplicationForm } from './ApplicationForm'
import { toPayload } from '../applicationForm'
import { navigate } from '../router'

interface Props {
  app: Application
  statuses: StatusInfo[]
  onChanged: (app: Application) => void
  onDeleted: (id: number) => void
  onClose: () => void
}

// Painel lateral com os detalhes da vaga, mudança de fase com nota,
// histórico, edição e exclusão. O App passa key={id-status}, então o
// estado do painel recomeça quando a fase muda.
export function ApplicationDetail({ app, statuses, onChanged, onDeleted, onClose }: Props) {
  const [history, setHistory] = useState<HistoryEntry[]>([])
  const [editing, setEditing] = useState(false)
  const [nextStatus, setNextStatus] = useState<StatusValue>(app.status)
  const [note, setNote] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [hasResume, setHasResume] = useState(false)

  const label = (s: StatusValue | null) => statuses.find((x) => x.value === s)?.label ?? s

  // Recarrega o histórico quando a vaga muda (inclusive depois de arrastar no quadro).
  useEffect(() => {
    api.history(app.id).then(setHistory).catch((e) => setError(e.message))
  }, [app.id, app.updated_at])

  useEffect(() => {
    api.tailoredResumes().then(
      (list) => setHasResume(list.some((t) => t.application_id === app.id && t.status === 'ready')),
      () => {}, // sem a lista, só não mostramos o atalho
    )
  }, [app.id])

  async function changeStatus() {
    setError(null)
    try {
      onChanged(await api.changeStatus(app.id, nextStatus, note))
      setNote('')
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Erro ao mudar a fase')
    }
  }

  async function remove() {
    if (!window.confirm(`Excluir a vaga de ${app.role} na ${app.company?.name}?`)) return
    try {
      await api.remove(app.id)
      onDeleted(app.id)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Erro ao excluir')
    }
  }

  return (
    <div className="overlay" onClick={onClose}>
      <aside className="drawer" onClick={(e) => e.stopPropagation()}>
        <header className="drawer-header">
          <div>
            <p className="card-company">{app.company?.name}</p>
            <h2>{app.role}</h2>
          </div>
          <button className="btn-ghost" onClick={onClose} aria-label="Fechar">
            ✕
          </button>
        </header>

        {editing ? (
          <ApplicationForm
            statuses={statuses}
            initial={app}
            showStatus={false}
            submitLabel="Salvar"
            onCancel={() => setEditing(false)}
            onSubmit={async (values) => {
              const payload = toPayload(values)
              delete payload.status // a fase muda pelo endpoint próprio, com histórico
              onChanged(await api.update(app.id, payload))
              setEditing(false)
            }}
          />
        ) : (
          <>
            <dl className="details">
              <Detail label="Fase" value={label(app.status) ?? ''} />
              <Detail label="Candidatura em" value={formatDate(app.applied_at)} />
              <Detail label="Modelo" value={app.work_model ? workModelLabels[app.work_model] : ''} />
              <Detail label="Local" value={app.location} />
              <Detail label="Salário" value={formatSalary(app)} />
              <Detail label="Origem" value={app.source} />
              {app.job_url && (
                <div>
                  <dt>Link</dt>
                  <dd>
                    <a href={app.job_url} target="_blank" rel="noreferrer">
                      Abrir vaga ↗
                    </a>
                  </dd>
                </div>
              )}
            </dl>
            {app.notes && <p className="notes">{app.notes}</p>}

            <section className="panel">
              <h3>Mudar fase</h3>
              <div className="status-change">
                <select value={nextStatus} onChange={(e) => setNextStatus(e.target.value as StatusValue)}>
                  {statuses.map((s) => (
                    <option key={s.value} value={s.value}>
                      {s.label}
                    </option>
                  ))}
                </select>
                <input placeholder="Nota (opcional)" value={note} onChange={(e) => setNote(e.target.value)} />
                <button className="btn-primary" onClick={changeStatus} disabled={nextStatus === app.status}>
                  Mudar
                </button>
              </div>
            </section>

            <section className="panel">
              <h3>Histórico</h3>
              <ol className="timeline">
                {[...history].reverse().map((h) => (
                  <li key={h.id}>
                    <span className={`dot status-${h.to_status}`} />
                    <div>
                      <p>
                        {h.from_status ? (
                          <>
                            {label(h.from_status)} → <strong>{label(h.to_status)}</strong>
                          </>
                        ) : (
                          <>
                            Criada em <strong>{label(h.to_status)}</strong>
                          </>
                        )}
                      </p>
                      {h.note && <p className="timeline-note">{h.note}</p>}
                      <time>{formatDateTime(h.changed_at)}</time>
                    </div>
                  </li>
                ))}
              </ol>
            </section>

            {error && <p className="error">{error}</p>}
            <div className="actions">
              <button className="btn-danger" onClick={remove}>
                Excluir
              </button>
              <button className="btn-secondary" onClick={() => setEditing(true)}>
                Editar
              </button>
              {(app.status === 'interest' || hasResume) && (
                <button className="btn-primary" onClick={() => navigate(`/candidatar?vaga=${app.id}`)}>
                  {hasResume ? 'Ver currículo' : 'Montar currículo'}
                </button>
              )}
            </div>
          </>
        )}
      </aside>
    </div>
  )
}

function Detail({ label, value }: { label: string; value?: string }) {
  if (!value) return null
  return (
    <div>
      <dt>{label}</dt>
      <dd>{value}</dd>
    </div>
  )
}
