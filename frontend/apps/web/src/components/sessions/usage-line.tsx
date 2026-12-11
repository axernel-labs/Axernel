import type { Run } from '@/api/runs'
import { runUsageLine } from '@/calc/usage-format'

/** Usage, its own element: tokens in, tokens out and cost, quiet until the
 *  gateway has recorded the final figures. */
export function UsageLine({ usage }: { usage: Run['usage'] }) {
  const line = runUsageLine(usage)
  if (line.kind === 'note') return <span className="text-meta text-fg-muted">{line.text}</span>
  return (
    <span className="flex flex-none items-center gap-1 whitespace-nowrap text-meta tabular-nums text-fg-muted">
      <span>{`${line.input} in`}</span>
      <span aria-hidden>·</span>
      <span>{`${line.output} out`}</span>
      {line.cost && (
        <>
          <span aria-hidden>·</span>
          <span>{line.cost}</span>
        </>
      )}
      {!line.settled && <span>(still measuring)</span>}
    </span>
  )
}
