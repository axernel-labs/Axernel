import type { ReactNode } from 'react'

/** A long form's Discard and primary action, kept in reach as the page scrolls. */
export function SaveBar({ children }: { children: ReactNode }) {
  return <div className="sticky top-0 z-20 -mx-3 mb-4 flex items-center gap-3 border-b border-border bg-card px-3 py-3">{children}</div>
}
