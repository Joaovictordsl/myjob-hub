import { useEffect, useState } from 'react'

export type Theme = 'dark' | 'light'

const KEY = 'myjob-theme'

// O index.html já aplicou o tema antes do primeiro render, para a tela não
// piscar. Aqui só lemos esse valor e guardamos as trocas.
export function useTheme() {
  const [theme, setTheme] = useState<Theme>(() =>
    document.documentElement.dataset.theme === 'light' ? 'light' : 'dark',
  )

  useEffect(() => {
    document.documentElement.dataset.theme = theme
    try {
      localStorage.setItem(KEY, theme)
    } catch {
      // Sem armazenamento (ex.: aba anônima restrita), o tema vale só nesta visita.
    }
  }, [theme])

  return { theme, toggle: () => setTheme((t) => (t === 'dark' ? 'light' : 'dark')) }
}
