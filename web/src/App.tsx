import { useEffect, useMemo, useRef, useState } from 'react'
import { api, type Application, type StatusInfo, type StatusValue } from './api'
import { Board } from './components/Board'
import { ApplicationForm } from './components/ApplicationForm'
import { toPayload } from './applicationForm'
import { ApplicationDetail } from './components/ApplicationDetail'
import { MoonIcon, SearchIcon, SunIcon } from './components/Icons'
import { ApplyPage } from './components/ApplyPage'
import { NavLink } from './components/NavLink'
import { navigate, useLocation } from './router'
import { useTheme } from './theme'

export default function App() {
  const [statuses, setStatuses] = useState<StatusInfo[]>([])
  const [applications, setApplications] = useState<Application[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [search, setSearch] = useState('')
  const searchRef = useRef<HTMLInputElement>(null)
  const { theme, toggle } = useTheme()
  const location = useLocation()
  const applying = location.pathname === '/candidatar'

  useEffect(() => {
    // "/" e endereços desconhecidos levam ao quadro.
    if (!['/candidaturas', '/candidatar'].includes(window.location.pathname)) {
      window.history.replaceState(null, '', '/candidaturas')
    }
  }, [])

  // "/" leva o foco para a busca, menos quando já se está digitando.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const el = e.target as HTMLElement
      if (e.key !== '/' || e.ctrlKey || e.metaKey || el.closest('input, textarea, select')) return
      e.preventDefault()
      searchRef.current?.focus()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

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
      <header className="topbar no-print">
        <h1 className="brand">
          <span className="brand-mark" aria-hidden="true" />
          MyJob Hub
        </h1>
        <nav className="nav">
          <NavLink to="/candidaturas" active={!applying}>
            Candidaturas
          </NavLink>
          <NavLink to="/candidatar" active={applying}>
            Candidatar
          </NavLink>
        </nav>
        <div className="search">
          <SearchIcon />
          <input
            ref={searchRef}
            type="search"
            aria-label="Buscar empresa ou cargo"
            placeholder="Buscar empresa ou cargo"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <kbd>/</kbd>
        </div>
        <div className="topbar-actions">
          <button
            className="btn-icon"
            onClick={toggle}
            aria-label={theme === 'dark' ? 'Usar modo claro' : 'Usar modo escuro'}
            title={theme === 'dark' ? 'Modo claro' : 'Modo escuro'}
          >
            {theme === 'dark' ? <SunIcon /> : <MoonIcon />}
          </button>
          <button className="btn-primary" onClick={() => setCreating(true)} disabled={!statuses.length}>
            + Nova vaga
          </button>
        </div>
      </header>

      {error && (
        <div className="banner no-print">
          {error}
          <button className="btn-ghost" onClick={() => setError(null)}>
            ✕
          </button>
        </div>
      )}

      {loading ? (
        <p className="loading">Carregando...</p>
      ) : (
        statuses.length > 0 &&
        (applying ? (
          <ApplyPage
            applications={filtered}
            selectedId={Number(location.searchParams.get('vaga')) || null}
            versionId={Number(location.searchParams.get('curriculo')) || null}
            onChanged={upsert}
          />
        ) : (
          <>
            <p className="summary">
              <strong>{applications.length}</strong> vagas · <strong>{active}</strong> em andamento
            </p>
            <Board statuses={statuses} applications={filtered} onMove={move} onOpen={setSelectedId} />
          </>
        ))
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
                const created = await api.create(toPayload(values))
                upsert(created)
                setCreating(false)
                if (applying) navigate(`/candidatar?vaga=${created.id}`)
              }}
            />
          </div>
        </div>
      )}

      {selected && !applying && (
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
