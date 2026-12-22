import { useState, type FormEvent } from 'react'
import { api, trackLabels, type Resume, type ResumeInput, type Track } from '../api'

const empty: ResumeInput = { title: '', track: 'go', language: 'pt', content: '' }

interface Props {
  resumes: Resume[]
  onChanged: (resumes: Resume[]) => void
  onClose: () => void
}

// Janela para ver, colar e editar os currículos-base que o agente lê.
export function BaseResumes({ resumes, onChanged, onClose }: Props) {
  const [selectedId, setSelectedId] = useState<number | null>(resumes[0]?.id ?? null)
  const [draft, setDraft] = useState<ResumeInput>(() => toInput(resumes[0]))
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  function select(resume?: Resume) {
    setSelectedId(resume?.id ?? null)
    setDraft(toInput(resume))
    setError(null)
  }

  async function run(action: () => Promise<void>) {
    setSaving(true)
    setError(null)
    try {
      await action()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Erro ao salvar')
    } finally {
      setSaving(false)
    }
  }

  const save = (e: FormEvent) => {
    e.preventDefault()
    void run(async () => {
      const saved = selectedId ? await api.updateResume(selectedId, draft) : await api.createResume(draft)
      onChanged([saved, ...resumes.filter((r) => r.id !== saved.id)])
      select(saved)
    })
  }

  const remove = () => {
    if (!selectedId || !window.confirm(`Excluir o currículo "${draft.title}"?`)) return
    void run(async () => {
      await api.removeResume(selectedId)
      const rest = resumes.filter((r) => r.id !== selectedId)
      onChanged(rest)
      select(rest[0])
    })
  }

  return (
    <div className="overlay" onClick={onClose}>
      <div className="modal modal-wide" onClick={(e) => e.stopPropagation()}>
        <header className="drawer-header">
          <h2>Currículos-base</h2>
          <button className="btn-ghost" onClick={onClose} aria-label="Fechar">
            ✕
          </button>
        </header>
        <p className="hint">O agente só pode usar fatos que estejam aqui. Mantenha estes textos atualizados.</p>
        <div className="chips">
          {resumes.map((r) => (
            <button key={r.id} className="chip" aria-pressed={r.id === selectedId} onClick={() => select(r)}>
              {r.title}
            </button>
          ))}
          <button className="chip" aria-pressed={selectedId === null} onClick={() => select()}>
            + Novo
          </button>
        </div>
        <form className="form" onSubmit={save}>
          <div className="grid">
            <label className="span-2">
              Nome
              <input required value={draft.title} onChange={(e) => setDraft({ ...draft, title: e.target.value })} />
            </label>
            <label>
              Trilha
              <select value={draft.track} onChange={(e) => setDraft({ ...draft, track: e.target.value as Track })}>
                {Object.entries(trackLabels).map(([value, label]) => (
                  <option key={value} value={value}>
                    {label}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Idioma
              <select
                value={draft.language}
                onChange={(e) => setDraft({ ...draft, language: e.target.value as Resume['language'] })}
              >
                <option value="pt">Português</option>
                <option value="en">Inglês</option>
              </select>
            </label>
            <label className="span-2">
              Texto em Markdown
              <textarea
                required
                className="code"
                rows={16}
                placeholder={'# Seu nome\n> Título profissional\n\n## Experiência\n### Cargo | Empresa | Período\n- **Tema:** o que você fez'}
                value={draft.content}
                onChange={(e) => setDraft({ ...draft, content: e.target.value })}
              />
            </label>
          </div>
          {error && <p className="error">{error}</p>}
          <div className="actions">
            {selectedId && (
              <button type="button" className="btn-danger" onClick={remove} disabled={saving}>
                Excluir
              </button>
            )}
            <button type="submit" className="btn-primary" disabled={saving}>
              {saving ? 'Salvando...' : 'Salvar'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}

function toInput(r?: Resume): ResumeInput {
  return r ? { title: r.title, track: r.track, language: r.language, content: r.content } : empty
}
