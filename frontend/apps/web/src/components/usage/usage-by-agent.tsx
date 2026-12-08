import { Link } from 'react-router-dom'
import { countOf } from '@/calc/count-of'
import { formatCompact, formatCost, formatShare, rowTokens, type UsageRow } from '@/calc/usage-totals'
import { EyebrowLabel } from '@/components/branded'
import { agentPath } from '@/lib/routes'

/** Each agent's part of the tokens on the page, heaviest first. The bar and
 *  the percentage are the same fact, so the bar is hidden from a reader. */
export function UsageByAgent({ rows, totalTokens }: { rows: UsageRow[]; totalTokens: number }) {
  return (
    <section className="flex flex-col gap-3">
      <EyebrowLabel tone="muted">By agent, share of tokens</EyebrowLabel>
      <ul className="flex flex-col gap-4">
        {rows.map((row) => {
          const tokens = rowTokens(row)
          return (
            <li key={row.key} className="flex flex-col gap-1.5">
              <div className="flex items-baseline justify-between gap-3">
                <Link to={agentPath(row.key)} title={row.label} className="min-w-0 truncate text-body font-medium text-foreground underline decoration-border-strong underline-offset-4 hover:decoration-foreground">
                  {row.label}
                </Link>
                <span className="text-meta tabular-nums text-foreground">{formatShare(tokens, totalTokens)}</span>
              </div>
              <div aria-hidden="true" className="h-1.5 w-full rounded-full bg-[var(--well)]">
                <div className="h-full rounded-full bg-fg-muted" style={{ width: totalTokens === 0 ? 0 : `${(tokens / totalTokens) * 100}%` }} />
              </div>
              <p className="text-meta tabular-nums text-fg-muted" title={`${tokens.toLocaleString('en-US')} tokens`}>
                {formatCompact(tokens)} tokens, {countOf(row.recordedRuns, 'run')}, {countOf(row.sessions, 'session')}, {formatCost(row)}
              </p>
            </li>
          )
        })}
      </ul>
    </section>
  )
}
