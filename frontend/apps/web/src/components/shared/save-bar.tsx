import { useEffect, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'

/** A form's Discard/primary bar. Renders nothing where it is mounted; it
 *  portals into `app-layout.tsx`'s `#page-sticky-bar` slot, the same way
 *  `PageHeader` portals a page's actions into the sheet header. */
export function SaveBar({ children }: { children: ReactNode }) {
  const [slot, setSlot] = useState<HTMLElement | null>(null)

  useEffect(() => {
    setSlot(document.getElementById('page-sticky-bar'))
  }, [])

  if (!slot) return null

  return createPortal(
    <div className="flex items-center gap-3 border-b border-border-subtle bg-card px-5 py-3">{children}</div>,
    slot,
  )
}
