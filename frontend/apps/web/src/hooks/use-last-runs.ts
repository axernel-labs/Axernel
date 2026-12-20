import { useCallback, useEffect, useState } from 'react'
import type { Agent } from '@/api/agents'
import { SessionSort } from '@/api/contract'
import { getRun } from '@/api/runs'
import { listSessions, type Session } from '@/api/sessions'
import { newestSessionByAgent, type LastRun } from '@/calc/last-runs'
import { mapBounded } from '@/lib/map-bounded'

const NEWEST = SessionSort.SESSION_SORT_NEWEST

export async function readLastRun(session: Session): Promise<LastRun> {
  return { session, run: session.latestRunId ? await getRun(session.id, session.latestRunId).catch(() => null) : null }
}

// ponytail: the API has no per-agent summary. One page of sessions covers
// every agent in use; only agents missing from it cost a read of their own.
async function load(agents: Agent[]): Promise<Map<string, LastRun>> {
  const newest = newestSessionByAgent((await listSessions({ sort: NEWEST })).items)
  const unseen = agents.filter((agent) => !newest.has(agent.id))
  for (const page of await mapBounded(unseen, (agent) => listSessions({ agentId: agent.id, sort: NEWEST }, 1, 1))) {
    for (const session of page.items) newest.set(session.agentId, session)
  }
  const last = await mapBounded([...newest.values()], readLastRun)
  return new Map(last.map((entry) => [entry.session.agentId, entry]))
}

export type LastRunsRead = {
  /** How each agent last ran, by agent id. Null until it is known; rows render without it. */
  lastRuns: Map<string, LastRun> | null
  failed: boolean
  retry: () => void
}

/** Pass a stable `agents`. */
export function useLastRuns(agents: Agent[]): LastRunsRead {
  const [lastRuns, setLastRuns] = useState<Map<string, LastRun> | null>(null)
  const [failed, setFailed] = useState(false)
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    if (agents.length === 0) {
      setLastRuns(null)
      setFailed(false)
      return
    }
    let cancelled = false
    setFailed(false)
    load(agents).then(
      (read) => {
        if (!cancelled) setLastRuns(read)
      },
      () => {
        if (!cancelled) setFailed(true)
      },
    )
    return () => {
      cancelled = true
    }
  }, [agents, attempt])
  return { lastRuns, failed, retry: useCallback(() => setAttempt((before) => before + 1), []) }
}
