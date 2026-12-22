import type { Fit, FitItem } from '../api'

const groups: { level: FitItem['level']; title: string }[] = [
  { level: 'match', title: 'Pontos que batem' },
  { level: 'gap', title: 'Pontos que faltam' },
  { level: 'miss', title: 'Pontos que não batem' },
]

// Quanto o currículo atende à vaga, requisito a requisito.
export function FitPanel({ fit }: { fit: Fit }) {
  const blocked = fit.items.some((i) => i.required && i.level === 'miss')
  return (
    <section className="fit" aria-labelledby="fit-title">
      <header>
        <h3 id="fit-title">Fit com a vaga</h3>
        <strong className="fit-score">{fit.score}%</strong>
      </header>
      <div className="fit-bar" aria-hidden="true">
        <span style={{ width: `${fit.score}%` }} />
      </div>
      {blocked && <p className="fit-blocked">A vaga exige algo que você não atende. Pode ser eliminatório.</p>}
      {groups.map(({ level, title }) => {
        const items = fit.items.filter((i) => i.level === level)
        if (items.length === 0) return null
        return (
          <div key={level} className={`fit-group fit-${level}`}>
            <h4>
              {title} ({items.length})
            </h4>
            <ul>
              {items.map((i) => (
                <li key={i.requirement}>
                  <strong>{i.requirement}</strong>
                  {i.required && <span className="tag">Obrigatório</span>}
                  <p>{i.evidence}</p>
                </li>
              ))}
            </ul>
          </div>
        )
      })}
    </section>
  )
}
