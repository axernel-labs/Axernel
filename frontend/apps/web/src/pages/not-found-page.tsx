import { EmptyState, SearchGlyph } from '@/components/branded'

/** Any address the shell has no screen for, shown inside the shell so the
 *  sidebar is still there to leave by. */
export function NotFoundPage() {
  return (
    <EmptyState
      icon={<SearchGlyph />}
      title="Page not found"
      description="Check the address or choose a page in the sidebar."
      className="h-full"
    />
  )
}
