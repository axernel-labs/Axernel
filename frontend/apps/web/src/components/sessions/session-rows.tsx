import { useNavigate } from 'react-router-dom'
import type { LastRun } from '@/calc/last-runs'
import { lastRunSummary, type RunTone } from '@/calc/last-runs'
import { formatDuration } from '@/calc/format-duration'
import { runSeconds } from '@/calc/run-stages'
import { absoluteAge, DataListCell, DataListName, DataListRow, relativeAge } from '@/components/branded'
import { sessionPath } from '@/lib/routes'
import { cn } from '@/lib/utils'
import { StageStrip } from './stage-strip'

export const SESSION_COLUMNS = 'minmax(0,2fr) minmax(80px,1fr) 130px 70px 80px'

const INK: Record<RunTone, string> = { muted: 'text-fg-muted', danger: 'text-danger', warn: 'text-warn', info: 'text-info' }

/** How a run went, in a word with its dot. */
export function RunWord({ last }: { last: LastRun | undefined }) {
  const { word, tone } = lastRunSummary(last)
  return (
    <span className={cn('inline-flex items-center gap-2 text-meta font-medium whitespace-nowrap', INK[tone])}>
      <span aria-hidden className="size-2 rounded-full bg-current" />
      {word}
    </span>
  )
}

/** Sessions, each with how its last run went and where the time went. */
export function SessionRows({ sessions, agentNames }: { sessions: LastRun[]; /** Left out on a page about one agent. */ agentNames?: Map<string, string> }) {
  const navigate = useNavigate()
  const now = new Date().toISOString()
  return (
    <div>
      {sessions.map((last) => {
        const { session, run } = last
        return (
          <DataListRow key={session.id} columns={SESSION_COLUMNS} label={session.name} onActivate={() => navigate(sessionPath(session.id))}>
            <DataListName name={session.name} secondary={agentNames && (agentNames.get(session.agentId) ?? session.agentId)} mono={false} />
            {run ? <StageStrip run={run} /> : <span />}
            <RunWord last={last} />
            <DataListCell numeric>{run ? formatDuration(runSeconds(run, now)) : ''}</DataListCell>
            <DataListCell title={absoluteAge(session.createdAt) ?? undefined}>{relativeAge(session.createdAt)}</DataListCell>
          </DataListRow>
        )
      })}
    </div>
  )
}
