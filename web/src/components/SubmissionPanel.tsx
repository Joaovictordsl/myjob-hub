import { useState } from 'react'
import { api, type Application, type Submission, type TailoredResume } from '../api'

interface Props {
  app: Application
  resume: TailoredResume
  submission?: Submission
  onSaved: (s: Submission) => void
  onClose: () => void
}

// Revisão antes do envio: o usuário confere as respostas e aprova a vaga.
export function SubmissionPanel({ app, resume, submission, onSaved, onClose }: Props) {
  const questions = submission?.questions ?? []
  const open = questions.filter((q) => !q.sensitive)
  const sensitive = questions.filter((q) => q.sensitive)
  const [answers, setAnswers] = useState<Record<string, string>>(() =>
    Object.fromEntries(open.map((q) => [q.id, q.answer ?? ''])),
  )
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const missing = open.some((q) => q.required && !answers[q.id]?.trim())

  async function approve() {
    setBusy(true)
    setError(null)
    try {
      onSaved(await api.requestSubmission(app.id, { tailored_resume_id: resume.id, answers }))
      onClose()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Erro ao aprovar')
      setBusy(false)
    }
  }

  return (
    <div className="overlay" onClick={onClose}>
      <div className="modal" role="dialog" aria-labelledby="submission-title" onClick={(e) => e.stopPropagation()}>
        <h2 id="submission-title">Me candidatar na {app.company?.name}</h2>
        <p className="hint">
          O agente vai abrir a vaga no seu Chrome, preencher seu nome e contato, anexar o PDF do currículo que está na
          tela e usar as respostas abaixo.
        </p>

        <div className="form questions">
          {open.map((q) => (
            <label key={q.id}>
              {q.label}
              {q.required && ' *'}
              {q.options?.length ? (
                <select value={answers[q.id]} onChange={(e) => setAnswers({ ...answers, [q.id]: e.target.value })}>
                  <option value="">Escolha</option>
                  {q.options.map((o) => (
                    <option key={o}>{o}</option>
                  ))}
                </select>
              ) : (
                <textarea
                  rows={2}
                  value={answers[q.id]}
                  onChange={(e) => setAnswers({ ...answers, [q.id]: e.target.value })}
                />
              )}
            </label>
          ))}
          {questions.length === 0 && (
            <p className="hint">
              Ainda não sei quais perguntas este formulário faz. Se houver alguma que os seus currículos não respondam, o
              agente para e pergunta aqui.
            </p>
          )}
        </div>

        {sensitive.length > 0 && (
          <div className="notes">
            <strong>Você responde direto na página da vaga:</strong> {sensitive.map((q) => q.label).join('; ')}. O hub não
            guarda esses dados. O agente preenche o resto e deixa a aba aberta para você terminar e enviar.
          </div>
        )}

        {error && <p className="error">{error}</p>}
        <div className="actions">
          <button className="btn-ghost" onClick={onClose}>
            Cancelar
          </button>
          <button className="btn-primary" onClick={approve} disabled={busy || missing}>
            {sensitive.length > 0 ? 'Aprovar preenchimento' : 'Aprovar e enviar'}
          </button>
        </div>
      </div>
    </div>
  )
}
