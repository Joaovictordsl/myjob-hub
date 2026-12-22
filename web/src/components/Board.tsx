import { useState } from 'react'
import type { Application, StatusInfo, StatusValue } from '../api'
import { daysSince, formatDate, formatSalary, workModelLabels } from '../format'

interface Props {
  statuses: StatusInfo[]
  applications: Application[]
  onMove: (id: number, to: StatusValue) => void
  onOpen: (id: number) => void
}

const STALE_DAYS = 14

// Quadro kanban: uma coluna por fase. Arrastar um card muda a fase
// (drag and drop nativo do HTML, sem biblioteca).
export function Board({ statuses, applications, onMove, onOpen }: Props) {
  const [dragOver, setDragOver] = useState<StatusValue | null>(null)

  return (
    <div className="board">
      {statuses.map((st) => {
        const items = applications.filter((a) => a.status === st.value)
        return (
          <section
            key={st.value}
            className={`column ${st.final ? 'column-final' : ''} ${dragOver === st.value ? 'drag-over' : ''}`}
            onDragOver={(e) => {
              e.preventDefault()
              setDragOver(st.value)
            }}
            onDragLeave={() => setDragOver(null)}
            onDrop={(e) => {
              e.preventDefault()
              setDragOver(null)
              const id = Number(e.dataTransfer.getData('text/plain'))
              if (id) onMove(id, st.value)
            }}
          >
            <header className="column-header">
              <span className={`dot status-${st.value}`} />
              <h2>{st.label}</h2>
              <span className="count">{items.length}</span>
            </header>
            <div className="column-body">
              {items.map((app) => (
                <Card key={app.id} app={app} onOpen={() => onOpen(app.id)} />
              ))}
              {items.length === 0 && <p className="empty">Arraste uma vaga para cá</p>}
            </div>
          </section>
        )
      })}
    </div>
  )
}

function Card({ app, onOpen }: { app: Application; onOpen: () => void }) {
  const idle = daysSince(app.updated_at)
  const finalStatus = ['offer', 'rejected', 'withdrawn'].includes(app.status)
  const salary = formatSalary(app)

  return (
    <article
      className="card"
      draggable
      onDragStart={(e) => {
        e.dataTransfer.setData('text/plain', String(app.id))
        e.dataTransfer.effectAllowed = 'move'
      }}
      onClick={onOpen}
      onKeyDown={(e) => e.key === 'Enter' && onOpen()}
      tabIndex={0}
    >
      <div className="card-top">
        <span className="avatar" aria-hidden="true">
          {app.company?.name.charAt(0).toUpperCase()}
        </span>
        <p className="card-company">{app.company?.name}</p>
        {app.applied_at && <time className="card-date">{formatDate(app.applied_at)}</time>}
      </div>
      <h3 className="card-role">{app.role}</h3>
      <div className="card-meta">
        {app.work_model && <span className="tag">{workModelLabels[app.work_model]}</span>}
        {app.location && <span className="tag">{app.location}</span>}
        {salary && <span className="tag">{salary}</span>}
      </div>
      {app.job_url && (
        <a
          className="card-link"
          href={app.job_url}
          target="_blank"
          rel="noreferrer"
          draggable={false}
          // Abre só a vaga, sem abrir também o painel de detalhes.
          onClick={(e) => e.stopPropagation()}
          onKeyDown={(e) => e.stopPropagation()}
        >
          Ver vaga ↗
        </a>
      )}
      {!finalStatus && idle >= STALE_DAYS && (
        <p className="card-stale">Parada há {idle} dias</p>
      )}
    </article>
  )
}
