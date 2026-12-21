import { Link, useNavigate } from 'react-router-dom'
import type { Agent } from '@/api/agents'
import { lastRunSummary, type LastRun } from '@/calc/last-runs'
import { absoluteAge, DataListActions, DataListCell, DataListName, DataListRow, relativeAge } from '@/components/branded'
import { RunWord } from '@/components/sessions/session-rows'
import { Button } from '@/components/ui/button'
import { agentPath, editAgentPath, runAgentPath } from '@/lib/routes'

export const AGENT_COLUMNS = 'minmax(0,2fr) minmax(0,1fr) 190px 130px'

/** One page of the project's agents. How each last ran fills in a moment
 *  after the rows. */
export function AgentList({ agents, lastRuns }: { agents: Agent[]; lastRuns: Map<string, LastRun> | null }) {
  const navigate = useNavigate()
  return (
    <div>
      {agents.map((agent) => {
        const { version, spec } = agent.currentVersion
        const last = lastRuns?.get(agent.id)
        const { at } = lastRunSummary(last)
        const connections = spec.mcpConnections.map(({ connectionName }) => connectionName).join(', ')
        return (
          <DataListRow key={agent.id} columns={AGENT_COLUMNS} label={agent.name} onActivate={() => navigate(agentPath(agent.id))}>
            <DataListName name={agent.name} secondary={[`Version ${version}`, agent.description].filter(Boolean).join(' · ')} mono={false} />
            <DataListCell title={connections}>{connections || 'No connections'}</DataListCell>
            <div className="flex min-w-0 items-center gap-2">
              {lastRuns && <RunWord last={last} />}
              {at && (
                <span className="truncate text-meta text-fg-muted" title={absoluteAge(at) ?? undefined}>
                  {relativeAge(at)}
                </span>
              )}
            </div>
            <DataListActions className="opacity-100">
              <Button asChild variant="ghost" size="sm">
                <Link to={editAgentPath(agent.id)} aria-label={`Edit ${agent.name}`}>Edit</Link>
              </Button>
              <Button asChild variant="outline" size="sm">
                <Link to={runAgentPath(agent.id)} aria-label={`Run ${agent.name}`}>Run</Link>
              </Button>
            </DataListActions>
          </DataListRow>
        )
      })}
    </div>
  )
}
