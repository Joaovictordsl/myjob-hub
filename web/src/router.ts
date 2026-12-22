import { useEffect, useState } from 'react'

// Roteamento mínimo com a History API: são só duas páginas.
export function navigate(to: string) {
  window.history.pushState(null, '', to)
  window.dispatchEvent(new PopStateEvent('popstate'))
}

export function useLocation() {
  const read = () => window.location.pathname + window.location.search
  const [location, setLocation] = useState(read)

  useEffect(() => {
    const update = () => setLocation(read())
    window.addEventListener('popstate', update)
    return () => window.removeEventListener('popstate', update)
  }, [])

  return new URL(location, window.location.origin)
}
