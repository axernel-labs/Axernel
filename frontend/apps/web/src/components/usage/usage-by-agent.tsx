import { useNavigate } from 'react-router-dom'
import type { ProjectUsage } from '@/api/usage'
import { countOf } from '@/calc/count-of'
import { runCount, type UsageMeasure } from '@/calc/usage-totals'
import { DataListCell, DataListRow, SectionHeader } from '@/components/branded'
import { agentPath } from '@/lib/routes'

const COLUMNS = 'minmax(120px,200px) minmax(0,1fr) 80px 140px'

/** Each agent's part, heaviest first, drawn against the heaviest. */
export function UsageByAgent({ agents, agentNames, measure }: { agents: ProjectUsage['byAgent']; agentNames: Map<string, string>; measure: UsageMeasure }) {
  const navigate = useNavigate()
  const ranked = [...agents].sort((a, b) => measure.valueOf(b.usage) - measure.valueOf(a.usage))
  const most = measure.valueOf(ranked[0].usage)
  return (
    <section>
      <SectionHeader title={`${measure.heading} by agent`} />
      {ranked.map(({ agentId, usage }) => {
        const name = agentNames.get(agentId) ?? agentId
        return (
          <DataListRow key={agentId} columns={COLUMNS} label={name} onActivate={() => navigate(agentPath(agentId))} className="min-h-12">
            <span className="truncate text-body font-medium" title={name}>
              {name}
            </span>
            <span aria-hidden className="h-2 overflow-hidden rounded-full bg-[var(--well)]">
              <span className="block h-full rounded-full bg-foreground" style={{ width: most === 0 ? 0 : `${(measure.valueOf(usage) / most) * 100}%` }} />
            </span>
            <DataListCell numeric className="text-right">{countOf(runCount(usage), 'run')}</DataListCell>
            <span className="text-right text-body tabular-nums">{measure.format(usage)}</span>
          </DataListRow>
        )
      })}
    </section>
  )
}
