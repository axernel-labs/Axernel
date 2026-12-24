import { useCallback, useEffect, useRef, useState, type ComponentProps } from 'react'
import { Link, useParams } from 'react-router-dom'
import { getAgent, getAgentVersion, type Agent, type AgentVersion } from '@/api/agents'
import { getComputeProvider } from '@/api/compute-providers'
import { getConfiguredModel } from '@/api/configured-models'
import { listAllEnvironments } from '@/api/environments'
import { listAllFiles, uploadFile, type PlatformFile } from '@/api/files'
import { cancelRun, createRun, listAllRuns, type CreateRunRequest, type Run, type RunQuestion } from '@/api/runs'
import { closeSession, getSession, getSessionUsage, type Session, type SessionUsage } from '@/api/sessions'
import { APIErrorCode } from '@/api/contract'
import { isNotFound, refusedWith } from '@/api/refusals'
import { inputSummary } from '@/calc/answer-shape'
import { orderRunsOldestFirst } from '@/calc/run-order'
import { isTerminalPhase } from '@/calc/run-phase'
import { closeAction, CLOSE_BLOCKED_WHILE_RUNNING, composerState, SEND_BLOCKED_WHILE_RUNNING } from '@/calc/session-state'
import { DataListSkeleton, EmptyState, StatusText } from '@/components/branded'
import { computeProviderLabel } from '@/components/compute-providers/labels'
import { CancelRunAction } from '@/components/sessions/cancel-run-action'
import { CloseSessionAction } from '@/components/sessions/close-session-action'
import { ReplyComposer, type ReplyDraft } from '@/components/sessions/reply-composer'
import { RunComposer, type RunDraft } from '@/components/sessions/run-composer'
import { RunTurn } from '@/components/sessions/run-turn'
import { SessionFacts } from '@/components/sessions/session-facts'
import { SplitScreen } from '@/components/split-screen'
import { Button } from '@/components/ui/button'
import { SegmentedControl, type SegmentedControlOption } from '@/components/ui/segmented-control'
import { toast } from '@/components/ui/use-toast'
import { useIdempotentSend } from '@/hooks/use-idempotent-send'
import { useRunActivity } from '@/hooks/use-run-activity'
import { agentPath, ROUTES } from '@/lib/routes'

const USAGE_POLL_MS = 5000

type Panel = 'activity' | 'session'

const PANELS: SegmentedControlOption<Panel>[] = [
  { value: 'activity', label: 'Activity' },
  { value: 'session', label: 'Session' },
]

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
    computeName: compute ? computeProviderLabel(compute) : undefined,
  }
}

function refusal(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback
}

/**
 * Wires one run's live activity to the pure `RunTurn`. A run still working
 * when it mounts is watched live; a settled one replays its stored events
 * once. `onChange` tells the page a watched run moved, so the session's own
 * state and usage are read again.
 */
function HistoryRun({
  fallback,
  onChange,
  ...turn
}: Omit<ComponentProps<typeof RunTurn>, 'run' | 'activity' | 'connection' | 'rawEvents'> & { fallback: Run; onChange: () => void }) {
  const { run, activity, connection, rawEvents } = useRunActivity(fallback.sessionId, fallback)
  const phase = run.status.phase
  const usageState = run.usage?.state
  const watched = !isTerminalPhase(fallback.status.phase)
  // A later run can delete this run's checkpoint, and only the page's list sees that.
  const deleted = fallback.status.checkpoint?.deletedAt ? fallback.status.checkpoint : undefined
  const shown = deleted ? { ...run, status: { ...run.status, checkpoint: deleted } } : run

  useEffect(() => {
    if (watched) onChange()
  }, [watched, phase, usageState, onChange])

  return <RunTurn run={shown} activity={activity} connection={connection} rawEvents={rawEvents} {...turn} />
}

/**
 * `/sessions/:sessionId`: the session read back on every visit, so a direct
 * link or a reload works. Its runs read downwards, each with its answer; the
 * panel holds the steps of one of them, or the session's standing facts; the
 * next input waits in a bar until it is asked for.
 *
 * The composer and Close read the session's own state, never the last run's:
 * idle takes the next input, running lets it be written but not sent,
 * requires_action asks for the agent's questions to be answered, closed has
 * nothing to send.
 */
export function SessionPage() {
  const { sessionId } = useParams<{ sessionId: string }>()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [names, setNames] = useState<Names>({})
  const [panel, setPanel] = useState<Panel>('activity')
  // The run whose steps show; none picked means the latest.
  const [pickedRunId, setPickedRunId] = useState<string | null>(null)
  const [stepsHost, setStepsHost] = useState<HTMLElement | null>(null)
  const [composing, setComposing] = useState(false)
  const [cancelling, setCancelling] = useState<string | null>(null)
  const [rerunning, setRerunning] = useState(false)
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
    setPickedRunId(null)
    setComposing(false)
    loadHistory(sessionId!)
      .then(async (history) => {
        if (cancelled) return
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
  }, [sessionId])

  // Usage is measured after a run settles, so a settled run no longer asks for
  // a reload; read again until nothing is left to measure.
  const measuring = loaded.status === 'ready' && (loaded.usage?.pendingRuns ?? 0) > 0
  useEffect(() => {
    if (!measuring) return
    const timer = setTimeout(() => void reload(), USAGE_POLL_MS)
    return () => clearTimeout(timer)
  }, [measuring, loaded, reload])

  // A long answer is read from its top, so the page opens on the latest run's start.
  const latestRunId = loaded.status === 'ready' ? loaded.runs.at(-1)?.id : undefined
  useEffect(() => {
    if (latestRunId) document.getElementById(`run-${latestRunId}`)?.scrollIntoView({ block: 'start' })
  }, [latestRunId])

  if (loaded.status === 'loading') return <div className="p-8"><DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} /></div>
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
  const lastRun = [...runs].reverse().find((run) => 'data' in run.spec.input)
  const lastInput = lastRun && 'data' in lastRun.spec.input ? lastRun.spec.input : undefined
  const workingRunId = composer.kind === 'locked' ? session.latestRunId : undefined
  const close = closeAction(session.state)
  const shownRun = runs.find((run) => run.id === pickedRunId) ?? runs.at(-1)
  // With no input to repeat there is nothing for the bar to offer.
  const barred = (composer.kind === 'input' || composer.kind === 'locked') && lastInput !== undefined && !composing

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
    setPickedRunId(null)
    setComposing(false)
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
      setCancelling(runId)
      return null
    } catch (error) {
      return refusal(error, 'The run could not be cancelled.')
    }
  }

  /** The last input once more. What the session does not already supply, such
   *  as an authorization, is asked for in the box below instead. */
  async function runAgain(input: NonNullable<typeof lastInput>) {
    setRerunning(true)
    const attachments = input.attachments?.map(({ fileId, description }) => ({ fileId, description }))
    await startRun({ input: { data: input.data, attachments } }).catch((error: Error) => toast({ title: 'The run was not started', description: error.message, variant: 'destructive' }))
    setRerunning(false)
  }

  return (
    <SplitScreen
      title={session.name}
      subtitle={
        <>
          <Link to={ROUTES.sessions} className="underline underline-offset-3 hover:text-foreground">Sessions</Link>
          {' / '}
          <Link to={agentPath(agent.id)} className="underline underline-offset-3 hover:text-foreground">{agent.name}</Link>
          {` version ${version.version}`}
        </>
      }
      actions={
        <>
          <StatusText domain="session" state={session.state} />
          {workingRunId && <CancelRunAction requested={cancelling === workingRunId || runs.some((run) => run.id === workingRunId && run.cancellationRequestedAt !== undefined)} onCancel={() => handleCancel(workingRunId)} />}
          {close !== 'absent' && <CloseSessionAction onClose={handleClose} blockedReason={close === 'blocked' ? CLOSE_BLOCKED_WHILE_RUNNING : undefined} />}
        </>
      }
      footer={composer.kind !== 'reply' && (
        <>
          {barred && (
            <div className="flex items-center gap-2">
              <div className="min-w-0 flex-1 text-body text-fg-muted">
                {composer.kind === 'locked' ? 'The next run can start when this one finishes.' : (
                  <>
                    <p className="truncate">Last input <span className="ml-2 text-foreground">{inputSummary(lastInput.data)}</span></p>
                    <p className="text-meta">Repeating this input reuses its files and the session defaults.</p>
                  </>
                )}
              </div>
              {composer.kind === 'input' && (
                <Button type="button" variant="outline" loading={rerunning} loadingText="Starting" onClick={() => void runAgain(lastInput)}>
                  Run with last input
                </Button>
              )}
              <Button type="button" variant={composer.kind === 'input' ? 'default' : 'outline'} onClick={() => setComposing(true)}>
                {composer.kind === 'input' ? 'New run' : 'Draft next input'}
              </Button>
            </div>
          )}
          {(composer.kind === 'input' || composer.kind === 'locked') && !barred && (
            <RunComposer
              key={session.id}
              mcpConnections={spec.mcpConnections}
              mcpDefaults={session.mcpDefaults}
              inputSchema={spec.inputSchema}
              previousInput={lastInput?.data}
              timeoutMinutes={spec.limits.timeoutMinutes}
              files={files}
              onUploadFile={(file) => uploadFile('project', file)}
              footnote={composer.kind === 'locked' ? 'Draft the next input now. Send it when this run finishes.' : 'Send starts another run in this session.'}
              blockedReason={composer.kind === 'locked' ? SEND_BLOCKED_WHILE_RUNNING : undefined}
              onCancel={lastInput && (() => setComposing(false))}
              submit={({ data, attachments, mcpCredentials, timeoutMinutes }: RunDraft) => startRun({ input: { data, attachments }, mcpCredentials, timeoutMinutes })}
            />
          )}
          {composer.kind === 'closed' && <p className="text-body text-fg-muted">This session is closed. You can still view past runs.</p>}
        </>
      )}
      asideLabel="Activity and session"
      asideLatest={panel === 'activity' && shownRun && !isTerminalPhase(shownRun.status.phase) ? shownRun.id : undefined}
      asideHeader={
        <div className="flex items-center justify-between gap-3">
          <SegmentedControl size="sm" options={PANELS} value={panel} onValueChange={setPanel} aria-label="Panel" />
          {panel === 'activity' && shownRun && <span className="text-meta text-fg-muted">{`Run ${runs.indexOf(shownRun) + 1}`}</span>}
        </div>
      }
      aside={
        panel === 'activity' ? (
          <div ref={setStepsHost}>{runs.length === 0 && <p className="text-meta text-fg-muted">The steps of a run show up here.</p>}</div>
        ) : (
          <SessionFacts
            session={session}
            agentName={agent.name}
            pinnedVersion={version.version}
            harness={version.spec.harness}
            latestVersion={agent.currentVersion.version}
            usage={usage}
            {...names}
          />
        )
      }
    >
      {/* The last run fills the column, so a new one can start at its top: 248px is what surrounds it. */}
      <div className="flex flex-col gap-10 pt-6 [&>article:last-child]:min-h-[calc(100dvh-248px)] [&>article+article]:border-t [&>article+article]:border-border-subtle [&>article+article]:pt-8">
        {runs.map((run, index) => (
          <HistoryRun
            key={run.id}
            fallback={run}
            number={index + 1}
            outputSchema={spec.outputSchema}
            artifactRequirements={spec.artifacts}
            checkpointEnabled={session.checkpointEnabled}
            repliedQuestions={'reply' in run.spec.input ? (questionsOf.get(run.spec.input.reply.toRunId) ?? []) : []}
            reply={composer.kind === 'reply' && composer.runId === run.id && (
              <ReplyComposer
                questions={composer.questions}
                mcpConnections={spec.mcpConnections}
                mcpDefaults={session.mcpDefaults}
                files={files}
                onUploadFile={(file) => uploadFile('project', file)}
                submit={({ answers, attachments, mcpCredentials }: ReplyDraft) => startRun({
                  input: { reply: { toRunId: composer.runId, answers }, attachments },
                  mcpCredentials,
                })}
              />
            )}
            panel={run.id === shownRun?.id ? stepsHost : null}
            onShowSteps={() => {
              setPickedRunId(run.id)
              setPanel('activity')
            }}
            onChange={reload}
          />
        ))}
        {runs.length === 0 && <p className="text-body text-fg-muted">No runs yet. Send the first input below.</p>}
      </div>
    </SplitScreen>
  )
}
