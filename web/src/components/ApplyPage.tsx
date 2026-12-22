import { useEffect, useState } from 'react'
import { api, trackLabels, type Application, type Resume, type StatusInfo, type TailoredResume, type Track } from '../api'
import { navigate } from '../router'
import { formatDateTime } from '../format'
import { BaseResumes } from './BaseResumes'
import { ResumeDocument } from './ResumeDocument'

const POLL_MS = 5000

interface Props {
  applications: Application[]
  statuses: StatusInfo[]
  selectedId: number | null
  onChanged: (app: Application) => void
}

// Página /candidatar: escolher a vaga, pedir o currículo ao agente e baixar o PDF.
export function ApplyPage({ applications, statuses, selectedId, onChanged }: Props) {
  const [resumes, setResumes] = useState<Resume[]>([])
  const [tailored, setTailored] = useState<TailoredResume[]>([])
  const [loaded, setLoaded] = useState(false)
  const [managing, setManaging] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    Promise.all([api.resumes(), api.tailoredResumes()])
      .then(([base, list]) => {
        setResumes(base)
        setTailored(list)
        setLoaded(true)
      })
      .catch((e) => setError(e.message))
  }, [])

  // Enquanto houver pedido em aberto, verifica se o agente já terminou.
  const waiting = tailored.some((t) => t.status === 'pending')
  useEffect(() => {
    if (!waiting) return
    const timer = setInterval(() => {
      api.tailoredResumes().then(setTailored, () => {}) // falha passageira: tenta na próxima
    }, POLL_MS)
    return () => clearInterval(timer)
  }, [waiting])

  const isFinal = (a: Application) => statuses.find((s) => s.value === a.status)?.final ?? false
  const open = applications.filter((a) => !isFinal(a) || a.id === selectedId)
  const selected = applications.find((a) => a.id === selectedId)

  const upsert = (t: TailoredResume) =>
    setTailored((list) => [t, ...list.filter((x) => x.id !== t.id)].sort((a, b) => b.id - a.id))

  return (
    <main className="apply">
      <aside className="apply-side no-print">
        <section>
          <header className="side-header">
            <h2>Currículos-base</h2>
            <button className="btn-link" onClick={() => setManaging(true)} disabled={!loaded}>
              Gerenciar
            </button>
          </header>
          {loaded && resumes.length === 0 && <p className="hint">Nenhum ainda. Adicione um para o agente usar.</p>}
          <ul className="base-list">
            {resumes.map((r) => (
              <li key={r.id}>
                {r.title}
                <span className="tag">{trackLabels[r.track]}</span>
              </li>
            ))}
          </ul>
        </section>
        <section className="job-section">
          <h2>Escolha a vaga</h2>
          <ul className="job-list">
            {open.map((a) => {
              const mine = tailored.filter((t) => t.application_id === a.id)
              return (
                <li key={a.id}>
                  <button
                    className="job-item"
                    aria-pressed={a.id === selectedId}
                    onClick={() => navigate(`/candidatar?vaga=${a.id}`)}
                  >
                    <span className="card-company">{a.company?.name}</span>
                    <strong>{a.role}</strong>
                    {mine.some((t) => t.status === 'pending') ? (
                      <span className="job-state">Aguardando o agente</span>
                    ) : (
                      mine.length > 0 && <span className="job-state">Currículo pronto</span>
                    )}
                  </button>
                </li>
              )
            })}
          </ul>
          {open.length === 0 && <p className="hint">Nenhuma vaga aqui. Use "+ Nova vaga" para adicionar.</p>}
        </section>
      </aside>

      <section className="apply-main">
        {error && <p className="error no-print">{error}</p>}
        {!selected ? (
          <div className="apply-empty no-print">
            <h2>Escolha uma vaga</h2>
            <p>O agente adapta o seu currículo de Go ou de DevOps aos requisitos dela.</p>
          </div>
        ) : (
          loaded && (
            <JobResume
              key={selected.id}
              app={selected}
              versions={tailored.filter((t) => t.application_id === selected.id)}
              hasBase={resumes.length > 0}
              onSaved={upsert}
              onDeleted={(id) => setTailored((list) => list.filter((t) => t.id !== id))}
              onChanged={onChanged}
            />
          )
        )}
      </section>

      {managing && <BaseResumes resumes={resumes} onChanged={setResumes} onClose={() => setManaging(false)} />}
    </main>
  )
}

interface JobProps {
  app: Application
  versions: TailoredResume[] // da mais nova à mais antiga
  hasBase: boolean
  onSaved: (t: TailoredResume) => void
  onDeleted: (id: number) => void
  onChanged: (app: Application) => void
}

function JobResume({ app, versions, hasBase, onSaved, onDeleted, onChanged }: JobProps) {
  const pending = versions.find((t) => t.status === 'pending')
  const ready = versions.filter((t) => t.status === 'ready')
  const [versionId, setVersionId] = useState<number | null>(null)
  const current = ready.find((t) => t.id === versionId) ?? ready[0]

  const [track, setTrack] = useState<Track>(pending?.track ?? current?.track ?? guessTrack(app.role))
  const [description, setDescription] = useState(pending?.job_description ?? current?.job_description ?? '')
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

  const request = () =>
    run(async () => {
      onSaved(await api.requestResume(app.id, { track, job_description: description }))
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
        <header>
          <p className="card-company">{app.company?.name}</p>
          <h2>{app.role}</h2>
          {app.job_url && (
            <a className="card-link" href={app.job_url} target="_blank" rel="noreferrer">
              Ver vaga ↗
            </a>
          )}
        </header>

        <div className="request">
          <div className="chips" role="group" aria-label="Trilha do currículo">
            {(Object.keys(trackLabels) as Track[]).map((t) => (
              <button key={t} className="chip" aria-pressed={t === track} onClick={() => setTrack(t)}>
                {trackLabels[t]}
              </button>
            ))}
          </div>
          <label className="field">
            Descrição da vaga {app.job_url ? '(opcional: sem ela, o agente abre o link)' : '(esta vaga não tem link)'}
            <textarea
              rows={4}
              placeholder="Cole aqui os requisitos da vaga"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </label>
          <div className="request-actions">
            <button
              className="btn-primary"
              onClick={request}
              disabled={busy || !hasBase || (!app.job_url && !description.trim())}
            >
              {pending ? 'Atualizar pedido' : current ? 'Pedir nova versão' : 'Pedir currículo ao agente'}
            </button>
            {!hasBase && <span className="hint">Adicione um currículo-base primeiro.</span>}
          </div>
        </div>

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
                  {app.status === 'interest' && (
                    <button
                      className="btn-secondary"
                      disabled={busy}
                      onClick={() => run(async () => onChanged(await api.changeStatus(app.id, 'applied')))}
                    >
                      Já me candidatei
                    </button>
                  )}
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
    </>
  )
}

function guessTrack(role: string): Track {
  return /devops|sre|reliab|cloud|infra|platform|plataforma/i.test(role) ? 'devops' : 'go'
}
