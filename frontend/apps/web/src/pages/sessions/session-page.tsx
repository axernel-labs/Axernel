import { useCallback, useEffect, useRef, useState, type ComponentProps } from 'react'
import { useLocation, useParams } from 'react-router-dom'
import { getAgent, getAgentVersion, type Agent, type AgentVersion } from '@/api/agents'
import { getComputeProvider } from '@/api/compute-providers'
import { getConfiguredModel } from '@/api/configured-models'
import { listAllEnvironments } from '@/api/environments'
import { listAllFiles, uploadFile, type PlatformFile } from '@/api/files'
import { cancelRun, createRun, listAllRuns, type CreateRunRequest, type Run, type RunQuestion } from '@/api/runs'
import { closeSession, getSession, getSessionUsage, type Session, type SessionUsage } from '@/api/sessions'
import { APIErrorCode } from '@/api/contract'
import { isNotFound, refusedWith } from '@/api/refusals'
import { orderRunsOldestFirst } from '@/calc/run-order'
import { isTerminalPhase } from '@/calc/run-phase'
import { composerState } from '@/calc/session-state'
import { DataListSkeleton, EmptyState, RailNode, TimelineRail } from '@/components/branded'
import { ReplyComposer, type ReplyDraft } from '@/components/sessions/reply-composer'
import { RunComposer, type RunDraft } from '@/components/sessions/run-composer'
import { RunEntry } from '@/components/sessions/run-entry'
import { SessionFacts } from '@/components/sessions/session-facts'
import { SessionHeader } from '@/components/sessions/session-header'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useBreadcrumb } from '@/hooks/use-breadcrumb'
import { useIdempotentSend } from '@/hooks/use-idempotent-send'
import { useRunActivity } from '@/hooks/use-run-activity'

const USAGE_POLL_MS = 5000

const SESSION_MOVED_ON = [APIErrorCode.session_closed, APIErrorCode.input_required, APIErrorCode.input_request_superseded]

type History = { session: Session; runs: Run[]; usage: SessionUsage | null }

type Names = { modelName?: string; environmentName?: string; computeName?: string }

type Loaded =
  | { status: 'loading' }
  | { status: 'missing' }
  | { status: 'error' }
  | ({ status: 'ready'; agent: Agent; version: AgentVersion; files: PlatformFile[] } & History)

async function loadHistory(sessionId: string): Promise<History> {
  const [session, runs, usage] = await Promise.all([getSession(sessionId), listAllRuns(sessionId), getSessionUsage(sessionId).catch(() => null)])
  return { session, runs: orderRunsOldestFirst(runs), usage }
}

/** The names beside the session's ids. Each is a nicety: one that cannot be
 *  read leaves its row to the id or out.
 *  ponytail: an environment is named only while the pinned version is its
 *  current one; reading every environment's versions is not worth a fact row. */
async function loadNames(session: Session, version: AgentVersion): Promise<Names> {
  const [model, environments, compute] = await Promise.all([
    getConfiguredModel(version.configuredModelId).catch(() => null),
    listAllEnvironments().catch(() => []),
    getComputeProvider(session.computeProviderId).catch(() => null),
  ])
  const environment = environments.find((candidate) => candidate.currentVersion.id === version.environmentVersionId)
  return {
    modelName: model?.name,
    environmentName: environment && `${environment.name}, version ${environment.currentVersion.version}`,
    computeName: compute ? `${compute.name} (${compute.type})` : undefined,
  }
}

function refusal(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback
}

/**
 * Wires one run's live activity to the pure `RunEntry`. A run still working
 * when it mounts is watched live; a settled one replays its stored events
 * once. `onChange` tells the page a watched run moved, so the session's own
 * state and usage are read again.
 */
function HistoryRun({
  fallback,
  onChange,
  ...entry
}: Omit<ComponentProps<typeof RunEntry>, 'run' | 'activity' | 'connection' | 'rawEvents'> & { fallback: Run; onChange: () => void }) {
  const { run, activity, connection, rawEvents } = useRunActivity(fallback.sessionId, fallback)
  const phase = run.status.phase
  const usageState = run.usage?.state
  const watched = !isTerminalPhase(fallback.status.phase)

  useEffect(() => {
    if (watched) onChange()
  }, [watched, phase, usageState, onChange])

  return <RunEntry run={run} activity={activity} connection={connection} rawEvents={rawEvents} {...entry} />
}

/**
 * `/sessions/:sessionId`: the session read back on every visit, so a direct
 * link or a reload works. The newest run leads, under the next run's
 * composer; the session's standing facts sit beside the timeline.
 *
 * The composer and Close read the session's own state, never the last run's:
 * idle takes the next input, running locks it, requires_action asks for the
 * agent's questions to be answered, closed has nothing to send.
 */
export function SessionPage() {
  const { sessionId } = useParams<{ sessionId: string }>()
  const { pathname } = useLocation()
  const { setCustomLabel } = useBreadcrumb()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [names, setNames] = useState<Names>({})
  // The session rides in the request so that the same input sent in another
  // session never reuses this one's idempotency key.
  const send = useIdempotentSend((request: { projectId: string; sessionId: string; body: CreateRunRequest }, idempotencyKey: string) =>
    createRun({ projectId: request.projectId, sessionId: request.sessionId }, request.body, idempotencyKey),
  )
  // Every run's phase and usage change asks for a reload, so reads overlap;
  // only the newest one sent may land.
  const readsSent = useRef(0)

  const reload = useCallback(async () => {
    const sent = ++readsSent.current
    const history = await loadHistory(sessionId!).catch(() => null)
    if (history && sent === readsSent.current) setLoaded((current) => (current.status === 'ready' ? { ...current, ...history } : current))
  }, [sessionId])

  useEffect(() => {
    let cancelled = false
    readsSent.current++
    setLoaded({ status: 'loading' })
    loadHistory(sessionId!)
      .then(async (history) => {
        if (cancelled) return
        setCustomLabel(pathname, history.session.name)
        const [agent, version, files] = await Promise.all([
          getAgent(history.session.agentId),
          getAgentVersion(history.session.agentId, history.session.agentVersionId),
          listAllFiles('project'),
        ])
        if (cancelled) return
        setLoaded({ status: 'ready', agent, version, files, ...history })
        loadNames(history.session, version).then((next) => {
          if (!cancelled) setNames(next)
        })
      })
      .catch((error: unknown) => {
        if (!cancelled) setLoaded({ status: isNotFound(error) ? 'missing' : 'error' })
      })
    return () => {
      cancelled = true
    }
  }, [sessionId, pathname, setCustomLabel])

  // Usage is measured after a run settles, so a settled run no longer asks for
  // a reload; read again until nothing is left to measure.
  const measuring = loaded.status === 'ready' && (loaded.usage?.pendingRuns ?? 0) > 0
  useEffect(() => {
    if (!measuring) return
    const timer = setTimeout(() => void reload(), USAGE_POLL_MS)
    return () => clearTimeout(timer)
  }, [measuring, loaded, reload])

  if (loaded.status === 'loading') return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
  if (loaded.status === 'missing') return <EmptyState title="This session does not exist" description="It may belong to another project." />
  if (loaded.status === 'error') {
    return <EmptyState title="The session could not be loaded" action={<Button variant="outline" onClick={() => window.location.reload()}>Try again</Button>} />
  }

  const { session, runs, usage, agent, version, files } = loaded
  const composer = composerState(session)
  const spec = version.spec
  const questionsOf = new Map<string, RunQuestion[]>(
    runs.flatMap((run) => (run.status.submission && 'needsInput' in run.status.submission ? [[run.id, run.status.submission.needsInput.questions]] : [])),
  )
  const lastData = [...runs].reverse().find((run) => 'data' in run.spec.input)?.spec.input
  const previousInput = lastData && 'data' in lastData ? lastData.data : undefined
  const newestFirst = runs.map((run, index) => ({ run, number: index + 1 })).reverse()
  const headShown = composer.kind !== 'none'

  // A refusal (the session closed, a reply is owed, another run is unfinished)
  // means this page's copy of the session is out of date: read it again so the
  // composer shows what the platform will take now.
  async function startRun(body: CreateRunRequest) {
    try {
      await send({ projectId: session.projectId, sessionId: session.id, body })
    } catch (error) {
      // The read below swaps the composer that would show this, so say it here.
      if (SESSION_MOVED_ON.some((code) => refusedWith(error, code))) toast({ title: (error as Error).message })
      await reload()
      throw error
    }
    await reload()
  }

  async function handleClose(): Promise<string | null> {
    try {
      const closed = await closeSession(session.id)
      setLoaded((current) => (current.status === 'ready' ? { ...current, session: closed } : current))
      return null
    } catch (error) {
      return refusal(error, 'The session could not be closed.')
    }
  }

  async function handleCancel(runId: string): Promise<string | null> {
    try {
      await cancelRun(session.id, runId)
      return null
    } catch (error) {
      return refusal(error, 'The run could not be cancelled.')
    }
  }

  return (
    <div className="grid w-full max-w-[1180px] grid-cols-1 gap-x-14 gap-y-10 px-2.5 py-2 xl:grid-cols-[minmax(0,1fr)_320px]">
      <SessionHeader session={session} agentName={agent.name} onClose={handleClose} />
      <div className="min-w-0">
        <TimelineRail>
          {headShown && (
            <RailNode tone={composer.kind === 'reply' ? 'amber' : 'muted'} shape="ring" isLast={runs.length === 0}>
              <div className="pb-2 pt-3">
                {composer.kind === 'reply' && (
                  <ReplyComposer
                    key={composer.runId}
                    questions={composer.questions}
                    mcpConnections={spec.mcpConnections}
                    mcpDefaults={session.mcpDefaults}
                    submit={({ answers, mcpCredentials }: ReplyDraft) => startRun({
                      input: { reply: { toRunId: composer.runId, answers } },
                      mcpCredentials,
                    })}
                  />
                )}
                {(composer.kind === 'input' || composer.kind === 'locked') && (
                  <RunComposer
                    key={session.id}
                    mcpConnections={spec.mcpConnections}
                    mcpDefaults={session.mcpDefaults}
                    inputSchema={spec.inputSchema}
                    previousInput={previousInput}
                    files={files}
                    onUploadFile={(file) => uploadFile('project', file)}
                    locked={composer.kind === 'locked'}
                    lockedReason={
                      session.latestRunId && (
                        <>
                          {'A run is working in this session. '}
                          <a href={`#run-${session.latestRunId}`} className="text-foreground underline underline-offset-2">
                            View it
                          </a>
                        </>
                      )
                    }
                    footnote={`Runs on ${agent.name} version ${version.version}.`}
                    submit={({ data, attachments, mcpCredentials }: RunDraft) => startRun({ input: { data, attachments }, mcpCredentials })}
                  />
                )}
                {composer.kind === 'closed' && <p className="text-meta text-fg-muted">This session is closed. Its runs stay readable; start a new session to continue.</p>}
              </div>
            </RailNode>
          )}
          {newestFirst.map(({ run, number }, index) => (
            <HistoryRun
              key={run.id}
              fallback={run}
              number={number}
              isLast={index === newestFirst.length - 1}
              defaultOpen={index === 0}
              outputSchema={spec.outputSchema}
              artifactRequirements={spec.artifacts}
              checkpointEnabled={session.checkpointEnabled}
              repliedQuestions={'reply' in run.spec.input ? (questionsOf.get(run.spec.input.reply.toRunId) ?? []) : []}
              onCancel={() => handleCancel(run.id)}
              onChange={reload}
            />
          ))}
          {runs.length === 0 && composer.kind === 'none' && <p className="text-meta text-fg-muted">No runs yet.</p>}
        </TimelineRail>
      </div>
      <div className="xl:sticky xl:top-24 xl:self-start">
        <SessionFacts
          session={session}
          agentName={agent.name}
          pinnedVersion={version.version}
          runner={version.spec.runner}
          latestVersion={agent.currentVersion.version}
          usage={usage}
          {...names}
        />
      </div>
    </div>
  )
}
