import { Link } from 'react-router-dom'
import { absoluteAge, Panel, relativeAge } from '@/components/branded'
import { cn } from '@/lib/utils'

type VersionEntry = { id: string; version: number; createdAt: string }

/**
 * Every version of an agent or an environment, newest first. Each opens the
 * same page with that version shown (`?version=`); the current one opens the
 * page as it is. The one on screen is marked, so the list says what you are
 * reading.
 */
export function VersionHistory({
  versions,
  currentId,
  shownId,
  currentSearch = '',
  className,
}: {
  versions: VersionEntry[]
  currentId: string
  shownId: string
  /** The query that shows the current version, where it is not simply none. */
  currentSearch?: string
  className?: string
}) {
  return (
    <Panel title="Versions" count={versions.length} className={className}>
      <ul className="-mx-2 flex flex-col">
        {[...versions].reverse().map((entry) => {
          const shown = entry.id === shownId
          return (
            <li key={entry.id}>
              <Link
                to={{ search: entry.id === currentId ? currentSearch : `?version=${encodeURIComponent(entry.id)}` }}
                aria-current={shown ? 'page' : undefined}
                className={cn(
                  'focus-ring-edge flex h-8 items-center justify-between gap-3 rounded-md px-2 text-body transition-colors hover:bg-[var(--wash-hover)]',
                  shown ? 'bg-[var(--wash-selected)] font-medium text-foreground' : 'text-fg-2',
                )}
              >
                <span>{entry.id === currentId ? `Version ${entry.version}, current` : `Version ${entry.version}`}</span>
                <span className="text-meta font-normal text-fg-muted" title={absoluteAge(entry.createdAt) ?? undefined}>
                  {relativeAge(entry.createdAt)}
                </span>
              </Link>
            </li>
          )
        })}
      </ul>
    </Panel>
  )
}
