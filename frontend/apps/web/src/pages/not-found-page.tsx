import { EmptyState, SearchGlyph } from '@/components/branded'

/** Any address the shell has no screen for, shown inside the shell so the
 *  sidebar is still there to leave by. */
export function NotFoundPage() {
  return (
    <EmptyState
      icon={<SearchGlyph />}
      title="Nothing at this address"
      description="The page may have moved, or it is not built yet."
      className="h-full"
    />
  )
}
