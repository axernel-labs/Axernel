import { useState } from 'react'
import { SESSION_STATE_LABELS } from '@/calc/overview-stats'
import { formatCost, formatShare, rowTokens, type UsageSessionRow } from '@/calc/usage-totals'
import { absoluteAge, DataListCell, DataListHeader, DataListName, DataListRow, EyebrowLabel, relativeAge } from '@/components/branded'
import { Button } from '@/components/ui/button'

const COLUMNS = 'minmax(160px,1fr) 96px 48px 88px 116px 72px'
const LABELS = ['Session', 'State', 'Runs', 'Tokens', 'Cost', 'Started']

// ponytail: renders the heaviest 50 and grows by 50 on request; window the
// list if a project ever needs thousands of rows on screen at once.
const STEP = 50

function runsNote(row: UsageSessionRow): string | undefined {
  const parts = [row.pendingRuns > 0 && `${row.pendingRuns} still measuring`, row.unavailableRuns > 0 && `${row.unavailableRuns} not measurable`].filter(Boolean)
  return parts.length ? `${row.recordedRuns} recorded, ${parts.join(', ')}` : undefined
}

/** The sessions behind the figures, heaviest first: where a surprising
 *  total is traced to the session that caused it. */
export function UsageSessions({ rows, totalTokens, onOpen }: { rows: UsageSessionRow[]; totalTokens: number; onOpen: (sessionId: string) => void }) {
  const [shown, setShown] = useState(STEP)
  return (
    <section className="flex flex-col gap-3">
      <EyebrowLabel tone="muted">By session, heaviest first</EyebrowLabel>
      <div className="flex flex-col">
        <DataListHeader columns={COLUMNS} labels={LABELS} />
        {rows.slice(0, shown).map((row) => {
          const tokens = rowTokens(row)
          const note = runsNote(row)
          return (
            <DataListRow key={row.key} columns={COLUMNS} onActivate={() => onOpen(row.key)} label={row.label}>
              <DataListName name={row.label} secondary={row.agentName} mono={false} />
              <DataListCell>{SESSION_STATE_LABELS[row.state as keyof typeof SESSION_STATE_LABELS] ?? row.state}</DataListCell>
              <DataListCell numeric title={note}>
                {row.recordedRuns}
              </DataListCell>
              <DataListCell numeric title={`${row.inputTokens.toLocaleString('en-US')} in, ${row.outputTokens.toLocaleString('en-US')} out, ${formatShare(tokens, totalTokens)} of the tokens shown`}>
                {tokens.toLocaleString('en-US')}
              </DataListCell>
              <DataListCell numeric>{formatCost(row)}</DataListCell>
              <DataListCell title={absoluteAge(row.createdAt) ?? undefined}>{relativeAge(row.createdAt)}</DataListCell>
            </DataListRow>
          )
        })}
      </div>
      {rows.length > shown && (
        <Button variant="outline" className="self-start" onClick={() => setShown(shown + STEP)}>
          Show {Math.min(STEP, rows.length - shown)} more of {rows.length}
        </Button>
      )}
    </section>
  )
}
