import { Button } from '@/components/ui/button'

/** The end of a list longer than one page. A single page has no pager. */
export function Pagination({ page, totalPages, onPageChange }: { page: number; totalPages: number; onPageChange: (page: number) => void }) {
  if (totalPages <= 1) return null
  return (
    <nav aria-label="Pages" className="mt-3 flex items-center justify-between gap-3">
      <span className="text-body text-fg-muted">{`Page ${page} of ${totalPages}`}</span>
      <span className="flex gap-2">
        <Button type="button" variant="outline" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
          Previous
        </Button>
        <Button type="button" variant="outline" disabled={page >= totalPages} onClick={() => onPageChange(page + 1)}>
          Next
        </Button>
      </span>
    </nav>
  )
}
