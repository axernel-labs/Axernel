import { Link } from 'react-router-dom'
import type { ProjectUsage } from '@/api/usage'
import { countOf } from '@/calc/count-of'
import { formatCompact, formatCost, formatShare, runCount, totalTokens } from '@/calc/usage-totals'
import { EyebrowLabel } from '@/components/branded'
import { agentPath } from '@/lib/routes'

/** Each agent's part of the tokens on the page, heaviest first. The bar and
 *  the percentage are the same fact, so the bar is hidden from a reader. */
export function UsageByAgent({ agents, agentNames, periodTokens }: { agents: ProjectUsage['byAgent']; agentNames: Map<string, string>; periodTokens: number }) {
  return (
    <section className="flex flex-col gap-3">
      <EyebrowLabel tone="muted">By agent, share of tokens</EyebrowLabel>
      <ul className="flex flex-col gap-4">
        {agents.map(({ agentId, usage }) => {
          const name = agentNames.get(agentId) ?? agentId
          const tokens = totalTokens(usage)
          return (
            <li key={agentId} className="flex flex-col gap-1.5">
              <div className="flex items-baseline justify-between gap-3">
                <Link to={agentPath(agentId)} title={name} className="min-w-0 truncate text-body font-medium text-foreground underline decoration-border-strong underline-offset-4 hover:decoration-foreground">
                  {name}
                </Link>
                <span className="text-meta tabular-nums text-foreground">{formatShare(tokens, periodTokens)}</span>
              </div>
              <div aria-hidden="true" className="h-1.5 w-full rounded-full bg-[var(--well)]">
                <div className="h-full rounded-full bg-fg-muted" style={{ width: periodTokens === 0 ? 0 : `${(tokens / periodTokens) * 100}%` }} />
              </div>
              <p className="text-meta tabular-nums text-fg-muted" title={`${tokens.toLocaleString('en-US')} tokens`}>
                {formatCompact(tokens)} tokens, {countOf(runCount(usage), 'run')}, {countOf(usage.sessions, 'session')}, {formatCost(usage)}
              </p>
            </li>
          )
        })}
      </ul>
    </section>
  )
}
