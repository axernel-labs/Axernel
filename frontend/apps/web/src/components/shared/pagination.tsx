import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'

/** A list page with a `Pagination` at its end. It fills the sheet down to its
 *  edge, so the bar sits at the bottom under a short page too, and a row
 *  reached by keyboard scrolls clear of the bar. */
export function PaginatedPage({ children }: { children: ReactNode }) {
  return <div className="-mb-4 flex min-h-[calc(100%+1rem)] flex-col [&_[data-slot=data-list-row]]:scroll-mb-14">{children}</div>
}

/** Pinned to the bottom of the sheet, whatever the page's length, so Next and
 *  Previous stay where they were clicked. */
export function Pagination({ page, totalPages, onPageChange }: { page: number; totalPages: number; onPageChange: (page: number) => void }) {
  return (
    <div className="sticky bottom-0 mt-auto flex items-center justify-end gap-3 border-t border-border-subtle bg-card py-2 text-meta text-fg-muted">
      <Button type="button" variant="ghost" size="sm" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
        Previous
      </Button>
      <span>{`Page ${page} of ${totalPages}`}</span>
      <Button type="button" variant="ghost" size="sm" disabled={page >= totalPages} onClick={() => onPageChange(page + 1)}>
        Next
      </Button>
    </div>
  )
}
