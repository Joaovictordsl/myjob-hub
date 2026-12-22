import type { ReactNode } from 'react'

// Mostra o currículo no papel, a partir do Markdown que o agente grava:
//   # Nome            > título profissional      ## Seção
//   ### Cargo | Empresa | Período                - **Tema:** texto
// O texto vira elementos React, então HTML dentro dele aparece como texto.
export function ResumeDocument({ content }: { content: string }) {
  const blocks: ReactNode[] = []
  let items: ReactNode[] = []
  let inHeader = true

  const flush = () => {
    if (items.length) blocks.push(<ul key={`l${blocks.length}`}>{items}</ul>)
    items = []
  }

  content.split('\n').forEach((raw, i) => {
    const line = raw.trim()
    if (!line) return
    if (line.startsWith('- ')) {
      items.push(<li key={i}>{inline(line.slice(2))}</li>)
      return
    }
    flush()
    if (line.startsWith('### ')) {
      const parts = line.slice(4).split('|').map((p) => p.trim())
      blocks.push(
        <h3 key={i}>
          {parts.map((p, j) => (
            <span key={j}>{inline(p)}</span>
          ))}
        </h3>,
      )
    } else if (line.startsWith('## ')) {
      inHeader = false
      blocks.push(<h2 key={i}>{line.slice(3)}</h2>)
    } else if (line.startsWith('# ')) {
      blocks.push(<h1 key={i}>{line.slice(2)}</h1>)
    } else if (line.startsWith('> ')) {
      blocks.push(
        <p key={i} className="resume-headline">
          {inline(line.slice(2))}
        </p>,
      )
    } else {
      blocks.push(
        <p key={i} className={inHeader ? 'resume-contact' : undefined}>
          {inline(line)}
        </p>,
      )
    }
  })
  flush()

  return <article className="resume-page">{blocks}</article>
}

function inline(text: string): ReactNode[] {
  return text.split(/(\*\*.+?\*\*|\[[^\]]+\]\([^)\s]+\))/).map((part, i) => {
    if (part.startsWith('**') && part.endsWith('**') && part.length > 4) return <strong key={i}>{part.slice(2, -2)}</strong>
    const link = part.match(/^\[([^\]]+)\]\(((?:https?:|mailto:)[^)\s]+)\)$/)
    if (link) {
      return (
        <a key={i} href={link[2]} target="_blank" rel="noreferrer">
          {link[1]}
        </a>
      )
    }
    return part
  })
}
