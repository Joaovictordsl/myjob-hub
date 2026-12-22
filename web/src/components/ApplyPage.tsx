import { useEffect, useState } from 'react'
import { api, EMAIL_PLACEHOLDER, trackLabels, type Application, type Resume, type Submission, type TailoredResume } from '../api'
import { navigate } from '../router'
import { BaseResumes } from './BaseResumes'
import { JobPanel } from './JobPanel'

const POLL_MS = 5000

interface Props {
  applications: Application[]
  selectedId: number | null
  versionId: number | null // versão do currículo pedida na URL, usada para gerar o PDF
  onChanged: (app: Application) => void
}

// Página /candidatar: escolher a vaga, pedir o currículo ao agente e baixar o PDF.
export function ApplyPage({ applications, selectedId, versionId, onChanged }: Props) {
  const [resumes, setResumes] = useState<Resume[]>([])
  const [tailored, setTailored] = useState<TailoredResume[]>([])
  const [submissions, setSubmissions] = useState<Submission[]>([])
  const [loaded, setLoaded] = useState(false)
  const [managing, setManaging] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    Promise.all([api.resumes(), api.tailoredResumes(), api.submissions()])
      .then(([base, list, subs]) => {
        setResumes(base)
        setTailored(list)
        setSubmissions(subs)
        setLoaded(true)
      })
      .catch((e) => setError(e.message))
  }, [])

  // Enquanto houver algo com o agente, verifica se ele já terminou.
  const waiting =
    tailored.some((t) => t.status === 'pending') || submissions.some((s) => s.status === 'requested')
  useEffect(() => {
    if (!waiting) return
    const timer = setInterval(async () => {
      try {
        const [list, subs] = await Promise.all([api.tailoredResumes(), api.submissions()])
        const sent = subs.filter(
          (s) =>
            s.status === 'submitted' &&
            submissions.some((old) => old.application_id === s.application_id && old.status === 'requested'),
        )
        for (const s of sent) onChanged(await api.get(s.application_id))
        setTailored(list)
        setSubmissions(subs)
      } catch {
        // falha passageira: tenta na próxima
      }
    }, POLL_MS)
    return () => clearInterval(timer)
  }, [waiting, submissions, onChanged])

  // Troca o marcador pelo e-mail nos currículos-base e nos já montados.
  async function fillEmail(email: string) {
    const swap = (text: string) => text.replaceAll(EMAIL_PLACEHOLDER, email)
    for (const r of resumes.filter((r) => r.content.includes(EMAIL_PLACEHOLDER))) {
      const saved = await api.updateResume(r.id, {
        title: r.title,
        track: r.track,
        language: r.language,
        content: swap(r.content),
      })
      setResumes((list) => list.map((x) => (x.id === saved.id ? saved : x)))
    }
    for (const t of tailored.filter((t) => t.content?.includes(EMAIL_PLACEHOLDER))) {
      upsert(await api.editTailored(t.id, swap(t.content ?? '')))
    }
  }

  // Só vagas em que ainda não houve candidatura. As demais ficam no quadro.
  const open = applications.filter((a) => a.status === 'interest')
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
              const sub = submissions.find((s) => s.application_id === a.id)
              const fit = mine.find((t) => t.status === 'ready')?.fit
              return (
                <li key={a.id}>
                  <button
                    className="job-item"
                    aria-pressed={a.id === selectedId}
                    onClick={() => navigate(`/candidatar?vaga=${a.id}`)}
                  >
                    <span className="card-company">{a.company?.name}</span>
                    <strong>{a.role}</strong>
                    {fit && <span className="job-fit">{fit.score}% de fit</span>}
                    {sub?.status === 'requested' ? (
                      <span className="job-state">Candidatura na fila</span>
                    ) : sub?.status === 'needs_input' ? (
                      <span className="job-state">Precisa de você</span>
                    ) : mine.some((t) => t.status === 'pending') ? (
                      <span className="job-state">Aguardando o agente</span>
                    ) : (
                      mine.length > 0 && <span className="job-state">Currículo pronto</span>
                    )}
                  </button>
                </li>
              )
            })}
          </ul>
          {open.length === 0 && <p className="hint">Nenhuma vaga para se candidatar. Use "+ Nova vaga" ou rode /find-jobs no Claude Code.</p>}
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
            <JobPanel
              key={selected.id}
              app={selected}
              versions={tailored.filter((t) => t.application_id === selected.id)}
              initialVersion={versionId}
              hasBase={resumes.length > 0}
              submission={submissions.find((s) => s.application_id === selected.id)}
              onSubmission={(s) =>
                setSubmissions((list) => [s, ...list.filter((x) => x.application_id !== s.application_id)])
              }
              onEmail={fillEmail}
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
