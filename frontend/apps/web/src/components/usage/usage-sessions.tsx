import type { ProjectUsage, UsageTotals } from '@/api/usage'
import { formatCost, formatShare, runCount, totalTokens } from '@/calc/usage-totals'
import { absoluteAge, DataListCell, DataListHeader, DataListName, DataListRow, EyebrowLabel, relativeAge } from '@/components/branded'

const COLUMNS = 'minmax(160px,1fr) 48px 88px 116px 72px'
const LABELS = ['Session', 'Runs', 'Tokens', 'Cost', 'Started']

function runsNote({ recordedRuns, pendingRuns, unavailableRuns }: UsageTotals): string | undefined {
  const parts = [pendingRuns > 0 && `${pendingRuns} still measuring`, unavailableRuns > 0 && `${unavailableRuns} not measurable`].filter(Boolean)
  return parts.length ? `${recordedRuns} recorded, ${parts.join(', ')}` : undefined
}

/** The sessions that used the most tokens, as many as the platform sends:
 *  where a surprising total is traced to the session that caused it. */
export function UsageSessions({
  sessions,
  agentNames,
  periodTokens,
  onOpen,
}: {
  sessions: ProjectUsage['sessions']
  agentNames: Map<string, string>
  /** Every session's tokens, the ones not listed included. */
  periodTokens: number
  onOpen: (sessionId: string) => void
}) {
  return (
    <section className="flex flex-col gap-3">
      <EyebrowLabel tone="muted">Top sessions by tokens</EyebrowLabel>
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        {sessions.map(({ sessionId, name, agentId, createdAt, usage }) => {
          const tokens = totalTokens(usage)
          return (
            <DataListRow key={sessionId} columns={COLUMNS} onActivate={() => onOpen(sessionId)} label={name}>
              <DataListName name={name} secondary={agentNames.get(agentId) ?? agentId} mono={false} />
              <DataListCell numeric title={runsNote(usage)}>
                {runCount(usage)}
              </DataListCell>
              <DataListCell numeric title={`${usage.inputTokens.toLocaleString('en-US')} in, ${usage.outputTokens.toLocaleString('en-US')} out, ${formatShare(tokens, periodTokens)} of all tokens in this period`}>
                {tokens.toLocaleString('en-US')}
              </DataListCell>
              <DataListCell numeric>{formatCost(usage)}</DataListCell>
              <DataListCell title={absoluteAge(createdAt) ?? undefined}>{relativeAge(createdAt)}</DataListCell>
            </DataListRow>
          )
        })}
      </div>
    </section>
  )
}
