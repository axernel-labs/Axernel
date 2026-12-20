import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import type { Agent } from '@/api/agents'
import { RunStatusPhase, SessionSort, SessionState } from '@/api/contract'
import { listAllMCPAuthorizations } from '@/api/mcp-authorizations'
import { listAllMCPConnections, type MCPConnection } from '@/api/mcp-connections'
import { listSessions } from '@/api/sessions'
import { formatDuration } from '@/calc/format-duration'
import type { LastRun } from '@/calc/last-runs'
import { authorizationVerified } from '@/calc/mcp-authorizations'
import { typicalSeconds } from '@/calc/run-stages'
import { DataListSkeleton, EmptyState, relativeAge, SectionHeader } from '@/components/branded'
import { SessionRows } from '@/components/sessions/session-rows'
import { CopyWell } from '@/components/shared/copy-well'
import { Button } from '@/components/ui/button'
import { needsAuthorization } from '@/hooks/use-agent-call'
import { readLastRun } from '@/hooks/use-last-runs'
import { mapBounded } from '@/lib/map-bounded'
import { mcpConnectionPath, runAgentPath } from '@/lib/routes'

const SESSIONS_READ = 25
const SESSIONS_SHOWN = 5

type Activity = { status: 'loading' } | { status: 'error' } | { status: 'ready'; total: number; waiting: number; last: LastRun[] }

async function loadActivity(agentId: string): Promise<Activity> {
  const [newest, waiting] = await Promise.all([
    listSessions({ agentId, sort: SessionSort.SESSION_SORT_NEWEST }, 1, SESSIONS_READ),
    listSessions({ agentId, states: [SessionState.SESSION_STATE_REQUIRES_ACTION] }, 1, 1),
  ])
  return { status: 'ready', total: newest.total, waiting: waiting.total, last: await mapBounded(newest.items, readLastRun) }
}

/** The agent's connections nobody has authorized in this project yet. */
async function unauthorizedConnections(agent: Agent): Promise<MCPConnection[]> {
  const names = agent.currentVersion.spec.mcpConnections.map(({ connectionName }) => connectionName)
  if (names.length === 0) return []
  const connections = (await listAllMCPConnections()).filter((connection) => names.includes(connection.name) && needsAuthorization(connection))
  const ready = await mapBounded(connections, async ({ id }) => (await listAllMCPAuthorizations(id)).some(authorizationVerified))
  return connections.filter((_, index) => !ready[index])
}

function Stat({ label, value, detail }: { label: string; value: string | number; detail: string }) {
  return (
    <div className="min-w-0 px-4.5 py-4">
      <dt className="text-meta text-fg-muted">{label}</dt>
      <dd className="mt-0.5 text-[20px] font-semibold tabular-nums leading-7 text-foreground">{value}</dd>
      <dd className="truncate text-meta text-fg-muted">{detail}</dd>
    </div>
  )
}

/** How the agent is doing, and what stops it from running. */
export function AgentOverview({ agent, onOpenCode, onOpenSessions }: { agent: Agent; onOpenCode: () => void; onOpenSessions: () => void }) {
  const [activity, setActivity] = useState<Activity>({ status: 'loading' })
  const [unauthorized, setUnauthorized] = useState<MCPConnection[]>([])

  useEffect(() => {
    let cancelled = false
    loadActivity(agent.id).then(
      (next) => {
        if (!cancelled) setActivity(next)
      },
      () => {
        if (!cancelled) setActivity({ status: 'error' })
      },
    )
    unauthorizedConnections(agent).then(
      (next) => {
        if (!cancelled) setUnauthorized(next)
      },
      () => {},
    )
    return () => {
      cancelled = true
    }
  }, [agent])

  return (
    <div className="flex flex-col gap-8">
      {unauthorized.length > 0 && (
        <ul className="flex flex-col gap-2">
          {unauthorized.map(({ id, name }) => (
            <li key={id} className="flex flex-wrap items-center justify-between gap-4 rounded-lg bg-warn-bg px-4 py-3.5">
              <p className="text-body text-foreground">{`${name} has no working authorization in this project, so a session has to bring its own.`}</p>
              <Button asChild variant="outline">
                <Link to={mcpConnectionPath(id)}>Add one</Link>
              </Button>
            </li>
          ))}
        </ul>
      )}
      <div className="flex flex-wrap items-center justify-between gap-4 rounded-lg border border-border px-4.5 py-4">
        <div className="min-w-0">
          <h2 className="text-name font-semibold">Agent ID</h2>
          <p className="text-meta text-fg-muted">Your code starts sessions with it, on the current version.</p>
        </div>
        <div className="flex items-center gap-2">
          <CopyWell value={agent.id} label="agent ID" className="w-[400px]" />
          <Button type="button" variant="outline" onClick={onOpenCode}>
            Use in code
          </Button>
        </div>
      </div>
      {activity.status === 'loading' && <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={4} />}
      {activity.status === 'error' && <EmptyState title="Sessions could not be loaded" />}
      {activity.status === 'ready' && <Doing agent={agent} activity={activity} onOpenSessions={onOpenSessions} />}
    </div>
  )
}

function Doing({ agent, activity: { total, waiting, last }, onOpenSessions }: { agent: Agent; activity: Extract<Activity, { status: 'ready' }>; onOpenSessions: () => void }) {
  if (total === 0) {
    return (
      <EmptyState
        title="Not run yet"
        description="Try it on an input, then call it from your code."
        action={
          <Button asChild variant="outline">
            <Link to={runAgentPath(agent.id)}>Run it</Link>
          </Button>
        }
      />
    )
  }
  const failed = last.filter(({ run }) => run?.status.phase === RunStatusPhase.Failed).length
  const typical = typicalSeconds(last.flatMap(({ run }) => run ?? []))
  const covered = total > last.length ? `Of the newest ${last.length}` : `${Math.round((failed / last.length) * 100)}% of sessions`
  return (
    <>
      <dl className="grid grid-cols-4 divide-x divide-border-subtle rounded-lg border border-border">
        <Stat label="Sessions" value={total} detail={`Last one ${relativeAge(last[0].session.createdAt)}`} />
        <Stat label="Failed" value={failed} detail={failed ? covered : 'None'} />
        <Stat label="Waiting for a reply" value={waiting} detail={waiting ? 'Paused until answered' : 'None'} />
        <Stat label="Typical run" value={typical === null ? 'None yet' : formatDuration(typical)} detail="Median of completed runs" />
      </dl>
      <section>
        <SectionHeader
          title="Recent sessions"
          actions={
            total > SESSIONS_SHOWN && (
              <Button type="button" variant="ghost" size="sm" onClick={onOpenSessions}>
                See all
              </Button>
            )
          }
        />
        <SessionRows sessions={last.slice(0, SESSIONS_SHOWN)} />
      </section>
    </>
  )
}
