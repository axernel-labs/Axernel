import { Link } from 'react-router-dom'
import { TriangleAlert } from 'lucide-react'
import type { AttentionItem } from '@/calc/overview-stats'
import { countOf } from '@/calc/count-of'
import { absoluteAge, relativeAge } from '@/components/branded'
import { Card } from '@/components/ui/card'
import { sessionPath } from '@/lib/routes'
import { cn } from '@/lib/utils'

function itemDetail(item: AttentionItem): string {
  if (item.kind === 'input') return item.questions > 0 ? `Waiting on ${countOf(item.questions, 'answer')}` : 'Waiting on an answer'
  return item.message ?? 'A run failed'
}

/**
 * Sessions waiting on an answer and the sampled runs that failed, newest
 * first, each the way into its session. With none it keeps its place in the
 * grid as a plain card.
 */
export function NeedsAttention({ items, sessionsCovered }: { items: AttentionItem[]; sessionsCovered: number }) {
  const count = items.length
  return (
    <Card className={cn('h-full min-w-0 gap-4 p-5', count > 0 && 'border-warn-border bg-warn-bg')}>
      <div className="flex items-center justify-between gap-3">
        <h2 className={cn('flex items-center gap-2 text-name font-medium', count > 0 ? 'text-warn' : 'text-foreground')}>
          {count > 0 && <TriangleAlert aria-hidden className="size-4" />}
          Needs attention
        </h2>
        {count > 0 && <span className="text-meta tabular-nums text-fg-muted">{countOf(count, 'item')}</span>}
      </div>
      {count === 0 ? (
        <p className="text-meta text-fg-muted">Nothing needs attention.</p>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {items.map((item) => (
            <li key={item.key}>
              <Link to={sessionPath(item.sessionId)} className="flex flex-col gap-0.5 rounded-md p-2 hover:bg-[var(--wash-hover)] focus-ring-inset">
                <span className="flex items-baseline justify-between gap-3">
                  <span className="truncate text-body font-medium text-foreground">{item.sessionName}</span>
                  <span className="shrink-0 text-meta text-fg-muted" title={absoluteAge(item.at) ?? undefined}>
                    {relativeAge(item.at)}
                  </span>
                </span>
                <span className="flex min-w-0 items-center gap-2 text-meta">
                  <span className={cn('shrink-0 font-medium', item.kind === 'failed' ? 'text-danger' : 'text-warn')}>{item.kind === 'failed' ? 'Failed' : 'Requires action'}</span>
                  <span className="truncate text-fg-2">{itemDetail(item)}</span>
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
      <p className="mt-auto text-meta text-fg-muted">
        {sessionsCovered === 0 ? 'No session has a run yet.' : `Failed runs from the ${countOf(sessionsCovered, 'most recent session')}.`}
      </p>
    </Card>
  )
}
