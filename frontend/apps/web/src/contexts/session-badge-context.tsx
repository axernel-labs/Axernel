import * as React from 'react'
import { ORGANISATION_CHANGED, PROJECT_CHANGED } from '@/api/scope'

interface SessionBadgeValue {
  count: number
  setCount: (count: number) => void
}

const SessionBadgeContext = React.createContext<SessionBadgeValue | undefined>(undefined)

/**
 * The Sessions sidebar badge: how many of the current project's sessions are
 * running, as the Sessions list last counted them, whatever its filters. The
 * list page writes it and the sidebar, rendered once by `AppLayout` above
 * every route, reads it back. It lives above the project gate, so a change of
 * project or organisation clears it rather than show another project's count.
 */
export function SessionBadgeProvider({ children }: { children: React.ReactNode }) {
  const [count, setCount] = React.useState(0)

  React.useEffect(() => {
    const reset = () => setCount(0)
    window.addEventListener(PROJECT_CHANGED, reset)
    window.addEventListener(ORGANISATION_CHANGED, reset)
    return () => {
      window.removeEventListener(PROJECT_CHANGED, reset)
      window.removeEventListener(ORGANISATION_CHANGED, reset)
    }
  }, [])

  const value = React.useMemo<SessionBadgeValue>(() => ({ count, setCount }), [count])
  return <SessionBadgeContext.Provider value={value}>{children}</SessionBadgeContext.Provider>
}

export function useSessionBadge(): SessionBadgeValue {
  const value = React.useContext(SessionBadgeContext)
  if (!value) throw new Error('useSessionBadge must be used within a SessionBadgeProvider')
  return value
}
