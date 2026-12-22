import { useState } from 'react'
import { api, type Application } from '../api'

// Descrição da vaga guardada no hub. Se faltar, dá para colar aqui.
export function JobDescription({ app, onChanged }: { app: Application; onChanged: (app: Application) => void }) {
  const [expanded, setExpanded] = useState(false)
  const [draft, setDraft] = useState('')
  const [error, setError] = useState<string | null>(null)

  if (!app.description) {
    return (
      <section className="job-description">
        <label className="field">
          Esta vaga ainda não tem descrição. Cole aqui o texto do anúncio.
          <textarea rows={4} value={draft} onChange={(e) => setDraft(e.target.value)} />
        </label>
        {error && <p className="error">{error}</p>}
        <button
          className="btn-secondary"
          disabled={!draft.trim()}
          onClick={() =>
            api.update(app.id, { description: draft.trim() }).then(onChanged, (e: Error) => setError(e.message))
          }
        >
          Salvar descrição
        </button>
      </section>
    )
  }

  return (
    <section className="job-description">
      <h3>Descrição da vaga</h3>
      <div className={expanded ? 'job-text' : 'job-text job-text-short'}>
        {app.description.split('\n').map((raw, i) => {
          const line = raw.trim()
          if (!line) return null
          if (line.startsWith('## ')) return <h4 key={i}>{line.slice(3)}</h4>
          if (line.startsWith('- '))
            return (
              <p key={i} className="job-bullet">
                {line.slice(2)}
              </p>
            )
          return <p key={i}>{line}</p>
        })}
      </div>
      <button className="btn-link" aria-expanded={expanded} onClick={() => setExpanded(!expanded)}>
        {expanded ? 'Mostrar menos' : 'Ler tudo'}
      </button>
    </section>
  )
}
