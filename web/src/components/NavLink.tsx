import { navigate } from '../router'

export function NavLink({ to, active, children }: { to: string; active: boolean; children: string }) {
  return (
    <a
      href={to}
      aria-current={active ? 'page' : undefined}
      onClick={(e) => {
        if (e.metaKey || e.ctrlKey || e.shiftKey) return // deixa abrir em outra aba
        e.preventDefault()
        navigate(to)
      }}
    >
      {children}
    </a>
  )
}
