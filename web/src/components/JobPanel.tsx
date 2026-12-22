import { useState } from 'react'
import {
  api,
  EMAIL_PLACEHOLDER,
  trackLabels,
  type Application,
  type Submission,
  type TailoredResume,
  type Track,
} from '../api'
import { formatDateTime, formatSalary, workModelLabels } from '../format'
import { FitPanel } from './FitPanel'
import { JobDescription } from './JobDescription'
import { ResumeDocument } from './ResumeDocument'
import { SubmissionPanel } from './SubmissionPanel'

interface JobProps {
  app: Application
  versions: TailoredResume[] // da mais nova à mais antiga
  initialVersion: number | null
  hasBase: boolean
  submission?: Submission
  onSubmission: (s: Submission) => void
  onEmail: (email: string) => Promise<void>
  onSaved: (t: TailoredResume) => void
  onDeleted: (id: number) => void
  onChanged: (app: Application) => void
}

// Uma vaga: descrição, candidatura e o currículo montado para ela.
export function JobPanel({
  app,
  versions,
  initialVersion,
  hasBase,
  submission,
  onSubmission,
  onEmail,
  onSaved,
  onDeleted,
  onChanged,
}: JobProps) {
  const pending = versions.find((t) => t.status === 'pending')
  const ready = versions.filter((t) => t.status === 'ready')
  const [versionId, setVersionId] = useState<number | null>(initialVersion)
  const current = ready.find((t) => t.id === versionId) ?? ready[0]

  const [track, setTrack] = useState<Track>(pending?.track ?? current?.track ?? guessTrack(app.role))
  const [reviewing, setReviewing] = useState(false)
  const [email, setEmail] = useState('')
  const [draft, setDraft] = useState<string | null>(null) // texto em edição
  const [copied, setCopied] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function run(action: () => Promise<void>) {
    setBusy(true)
    setError(null)
    try {
      await action()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Algo deu errado')
    } finally {
      setBusy(false)
    }
  }

  const needsEmail = current?.content?.includes(EMAIL_PLACEHOLDER) ?? false
  const queued = submission?.status === 'requested'

  const request = () =>
    run(async () => {
      onSaved(await api.requestResume(app.id, { track, job_description: app.description ?? '' }))
      setVersionId(null)
    })

  // O navegador sugere o título da página como nome do PDF.
  function print() {
    const title = document.title
    const name = current?.content?.split('\n')[0].slice(2) ?? 'Curriculo'
    document.title = `${name} ${app.company?.name ?? ''}`.trim().replace(/[^\p{L}\p{N}]+/gu, '_')
    window.print()
    document.title = title
  }

  return (
    <>
      <div className="no-print apply-job">
        <header className="job-header">
          <div>
            <p className="card-company">{app.company?.name}</p>
            <h2>{app.role}</h2>
            <div className="card-meta">
              {app.work_model && <span className="tag">{workModelLabels[app.work_model]}</span>}
              {app.location && <span className="tag">{app.location}</span>}
              {formatSalary(app) && <span className="tag">{formatSalary(app)}</span>}
            </div>
            {app.job_url && (
              <a className="card-link" href={app.job_url} target="_blank" rel="noreferrer">
                Ver vaga ↗
              </a>
            )}
          </div>
          {app.status === 'interest' && (
            <div className="request-actions">
              <button
                className="btn-secondary"
                disabled={busy || queued}
                onClick={() => run(async () => onChanged(await api.changeStatus(app.id, 'applied')))}
              >
                Já me candidatei
              </button>
              <button
                className="btn-primary"
                disabled={!current || !app.job_url || needsEmail || queued || draft !== null}
                onClick={() => setReviewing(true)}
              >
                Me candidatar
              </button>
            </div>
          )}
        </header>

        {queued && (
          <div className="pending" role="status">
            <div>
              <strong>Candidatura na fila.</strong> Rode <code>/apply-job</code> no Claude Code aberto com{' '}
              <code>claude --chrome</code>.
            </div>
            <button
              className="btn-ghost"
              disabled={busy}
              onClick={() =>
                run(async () => {
                  await api.cancelSubmission(app.id)
                  onSubmission({ ...submission, status: 'draft' })
                })
              }
            >
              Cancelar
            </button>
          </div>
        )}
        {submission?.status === 'needs_input' && (
          <p className="notes">
            <strong>O agente precisa de você:</strong> {submission.note}
          </p>
        )}
        {needsEmail && (
          <form
            className="pending"
            onSubmit={(e) => {
              e.preventDefault()
              void run(() => onEmail(email.trim()))
            }}
          >
            <label className="field">
              Falta o seu e-mail nos currículos. Preencha uma vez e ele entra em todos.
              <input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
            </label>
            <button className="btn-primary" disabled={busy}>
              Preencher
            </button>
          </form>
        )}

        {current?.fit && <FitPanel fit={current.fit} />}
        <JobDescription app={app} onChanged={onChanged} />

        {pending && (
          <div className="pending" role="status">
            <div>
              <strong>Pedido na fila.</strong> Rode <code>/tailor-resume</code> no Claude Code. O currículo aparece aqui
              quando o agente terminar.
            </div>
            <button
              className="btn-ghost"
              disabled={busy}
              onClick={() =>
                run(async () => {
                  await api.removeTailored(pending.id)
                  onDeleted(pending.id)
                })
              }
            >
              Cancelar
            </button>
          </div>
        )}
        <details className="request" open={!current}>
          <summary>{current ? 'Gerar outra versão do currículo' : 'Montar currículo'}</summary>
          <div className="request-actions">
            <div className="chips" role="group" aria-label="Trilha do currículo">
              {(Object.keys(trackLabels) as Track[]).map((t) => (
                <button key={t} className="chip" aria-pressed={t === track} onClick={() => setTrack(t)}>
                  {trackLabels[t]}
                </button>
              ))}
            </div>
            <button
              className={current ? 'btn-secondary' : 'btn-primary'}
              onClick={request}
              disabled={busy || !hasBase || (!app.job_url && !app.description)}
            >
              {pending ? 'Atualizar pedido' : 'Pedir currículo ao agente'}
            </button>
            {!hasBase && <span className="hint">Adicione um currículo-base primeiro.</span>}
          </div>
        </details>
        {error && <p className="error">{error}</p>}

        {current && (
          <div className="result-bar">
            {ready.length > 1 ? (
              <select
                aria-label="Versão"
                value={current.id}
                onChange={(e) => {
                  setVersionId(Number(e.target.value))
                  setDraft(null)
                }}
              >
                {ready.map((t) => (
                  <option key={t.id} value={t.id}>
                    {trackLabels[t.track]}, {formatDateTime(t.created_at)}
                  </option>
                ))}
              </select>
            ) : (
              <span className="hint">
                {trackLabels[current.track]}, {formatDateTime(current.created_at)}
              </span>
            )}
            <div className="request-actions">
              {draft === null ? (
                <>
                  <button className="btn-secondary" onClick={() => setDraft(current.content ?? '')}>
                    Editar
                  </button>
                  <button
                    className="btn-secondary"
                    onClick={() =>
                      run(async () => {
                        await navigator.clipboard.writeText(current.content ?? '')
                        setCopied(true)
                        setTimeout(() => setCopied(false), 1500)
                      })
                    }
                  >
                    {copied ? 'Copiado' : 'Copiar texto'}
                  </button>
                  <button className="btn-primary" onClick={print}>
                    Baixar PDF
                  </button>
                </>
              ) : (
                <>
                  <button className="btn-ghost" onClick={() => setDraft(null)}>
                    Cancelar
                  </button>
                  <button
                    className="btn-primary"
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        onSaved(await api.editTailored(current.id, draft))
                        setDraft(null)
                      })
                    }
                  >
                    Salvar
                  </button>
                </>
              )}
            </div>
          </div>
        )}
        {current?.notes && <p className="notes">{current.notes}</p>}
      </div>

      {current &&
        (draft === null ? (
          <ResumeDocument content={current.content ?? ''} />
        ) : (
          <textarea
            className="code no-print"
            aria-label="Texto do currículo"
            rows={30}
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
          />
        ))}
      {reviewing && current && (
        <SubmissionPanel
          app={app}
          resume={current}
          submission={submission}
          onSaved={onSubmission}
          onClose={() => setReviewing(false)}
        />
      )}
    </>
  )
}

function guessTrack(role: string): Track {
  return /devops|sre|reliab|cloud|infra|platform|plataforma/i.test(role) ? 'devops' : 'go'
}
