import type { ReactNode } from 'react'
import { SheetHeader } from '@/components/sheet-header'
import { BreadcrumbProvider } from '@/contexts/breadcrumb-context'

/** A page or form story inside the real sheet header. Their title and actions
 *  portal into it, and `SaveBar` portals into `#page-sticky-bar`, a sibling of
 *  the header that `AppLayout` owns, so without both a bare mount shows neither. */
export function SheetHost({ children }: { children: ReactNode }) {
  return (
    <BreadcrumbProvider>
      <SheetHeader />
      <div id="page-sticky-bar" />
      {children}
    </BreadcrumbProvider>
  )
}
