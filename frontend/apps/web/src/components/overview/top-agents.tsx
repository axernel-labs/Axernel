import { Link } from 'react-router-dom'
import { ChevronRight } from 'lucide-react'
import { percent, type ActivityPeriod, type AgentShare } from '@/calc/overview-stats'
import { agentPath } from '@/lib/routes'
import { OverviewCard } from './overview-card'

const COLUMNS = 'grid grid-cols-[minmax(0,1fr)_48px_80px_48px_16px] items-center gap-4'

/** The agents that ran most in the period, each with its share of the runs. */
export function TopAgents({ agents, period }: { agents: AgentShare[]; period: ActivityPeriod }) {
  return (
    <OverviewCard title="Agents" sub={`Last ${period} days`}>
      {agents.length === 0 ? (
        <p className="text-meta text-fg-muted">{`No agent ran in the last ${period} days.`}</p>
      ) : (
        <div className="flex flex-col">
          <div aria-hidden className={`${COLUMNS} border-b border-border-subtle pb-2 text-column text-fg-muted`}>
            <span>Agent</span>
            <span>Runs</span>
            <span>Tokens</span>
            <span>Share</span>
          </div>
          <ul className="flex flex-col">
            {agents.map((agent) => (
              <li key={agent.agentId} className="border-b border-border-subtle last:border-b-0">
                <Link to={agentPath(agent.agentId)} className={`${COLUMNS} h-12 text-meta tabular-nums text-foreground hover:bg-[var(--wash-hover)] focus-ring-inset`}>
                  <span className="truncate text-body font-medium">{agent.name}</span>
                  <span>
                    {agent.runs.toLocaleString('en-US')}
                    <span className="sr-only"> runs,</span>
                  </span>
                  <span>
                    {agent.tokens.toLocaleString('en-US')}
                    <span className="sr-only"> tokens,</span>
                  </span>
                  <span>
                    {percent(agent.share)}
                    <span className="sr-only"> of the runs</span>
                  </span>
                  <ChevronRight aria-hidden className="size-4 text-fg-muted" />
                </Link>
              </li>
            ))}
          </ul>
        </div>
      )}
    </OverviewCard>
  )
}
