import { useEffect, useMemo, useState } from 'react'
import { api, type Application, type StatusInfo, type StatusValue } from './api'
import { Board } from './components/Board'
import { ApplicationForm } from './components/ApplicationForm'
import { toPayload } from './applicationForm'
import { ApplicationDetail } from './components/ApplicationDetail'

export default function App() {
  const [statuses, setStatuses] = useState<StatusInfo[]>([])
  const [applications, setApplications] = useState<Application[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [search, setSearch] = useState('')

  useEffect(() => {
    Promise.all([api.statuses(), api.list()])
      .then(([st, apps]) => {
        setStatuses(st)
        setApplications(apps)
      })
      .catch(() => setError('Não consegui falar com a API. Ela está rodando em localhost:8080? (make run)'))
      .finally(() => setLoading(false))
  }, [])

  const upsert = (app: Application) =>
    setApplications((list) => [app, ...list.filter((a) => a.id !== app.id)])

  // Atualiza o quadro na hora e desfaz se a API recusar.
  async function move(id: number, to: StatusValue) {
    const before = applications
    const current = before.find((a) => a.id === id)
    if (!current || current.status === to) return
    setApplications((list) => list.map((a) => (a.id === id ? { ...a, status: to } : a)))
    try {
      upsert(await api.changeStatus(id, to))
    } catch (e) {
      setApplications(before)
      setError(e instanceof Error ? e.message : 'Erro ao mover a vaga')
    }
  }

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase()
    if (!q) return applications
    return applications.filter(
      (a) => a.role.toLowerCase().includes(q) || a.company?.name.toLowerCase().includes(q),
    )
  }, [applications, search])

  const active = applications.filter((a) => !statuses.find((s) => s.value === a.status)?.final).length
  const selected = applications.find((a) => a.id === selectedId)

  return (
    <div className="app">
      <header className="topbar">
        <div>
          <h1>MyJob Hub</h1>
          <p className="subtitle">
            {applications.length} vagas · {active} em andamento
          </p>
        </div>
        <div className="topbar-actions">
          <input
            className="search"
            type="search"
            placeholder="Buscar empresa ou cargo"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <button className="btn-primary" onClick={() => setCreating(true)} disabled={!statuses.length}>
            + Nova vaga
          </button>
        </div>
      </header>

      {error && (
        <div className="banner">
          {error}
          <button className="btn-ghost" onClick={() => setError(null)}>
            ✕
          </button>
        </div>
      )}

      {loading ? (
        <p className="loading">Carregando...</p>
      ) : (
        statuses.length > 0 && (
          <Board statuses={statuses} applications={filtered} onMove={move} onOpen={setSelectedId} />
        )
      )}

      {creating && (
        <div className="overlay" onClick={() => setCreating(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h2>Nova vaga</h2>
            <ApplicationForm
              statuses={statuses}
              submitLabel="Adicionar"
              onCancel={() => setCreating(false)}
              onSubmit={async (values) => {
                upsert(await api.create(toPayload(values)))
                setCreating(false)
              }}
            />
          </div>
        </div>
      )}

      {selected && (
        <ApplicationDetail
          key={`${selected.id}-${selected.status}`}
          app={selected}
          statuses={statuses}
          onChanged={upsert}
          onDeleted={(id) => {
            setApplications((list) => list.filter((a) => a.id !== id))
            setSelectedId(null)
          }}
          onClose={() => setSelectedId(null)}
        />
      )}
    </div>
  )
}
