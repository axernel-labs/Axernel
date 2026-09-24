import type { AgentResult } from '@strands-agents/sdk'

import { buildUserPrompt, credentialEnvironmentValues, type Environment } from './agent-config.js'
import { createAgentEventObserver, EventObservationError, redactAgentMessages } from './events.js'
import type { RunExecutionContext, RunOutcome } from './io.js'
import { McpInitializationError } from './mcp.js'
import type { RunRequest } from './protocol/request.js'
import {
  completeSession,
  prepareSession,
  SessionCompletionError,
  SessionPreparationError,
  type PreparedSession,
} from './session.js'
import { createStrandsAgent, type ManagedStrandsAgent } from './strands-agent.js'

type FailureOutcome = Extract<RunOutcome, { readonly status: 'failed' }>
type FailureCode = FailureOutcome['error']['code']

type RunnerDependencies = {
  readonly environment?: Environment
  readonly changeDirectory?: (directory: string) => void
  readonly prepare?: (request: RunRequest) => Promise<PreparedSession>
  readonly createAgent?: (request: RunRequest, session: PreparedSession) => Promise<ManagedStrandsAgent>
  readonly complete?: (session: PreparedSession, agent: ManagedStrandsAgent['agent']) => Promise<void>
}

function cancelled(sessionId: string | null): RunOutcome {
  return { status: 'cancelled', sessionId, reason: 'Run was cancelled.' }
}

function failed(sessionId: string | null, code: FailureCode, message: string): FailureOutcome {
  return { status: 'failed', sessionId, error: { code, message } }
}

function throwIfCancelled(signal: AbortSignal): void {
  if (!signal.aborted) return
  const error = new Error('Run was cancelled')
  error.name = 'AbortError'
  throw error
}

async function consumeAgentStream(
  managed: ManagedStrandsAgent,
  prompt: string,
  maxSteps: number,
  context: RunExecutionContext,
  credentialValues: readonly string[],
): Promise<AgentResult> {
  const invocationState = {}
  const observer = createAgentEventObserver({
    invocationState,
    credentialValues,
    emit: context.emit,
  })
  const stream = managed.agent.stream(prompt, {
    invocationState,
    cancelSignal: context.signal,
    limits: { turns: maxSteps },
  })
  while (true) {
    const next = await stream.next()
    if (next.done) {
      observer.assertComplete()
      return next.value
    }
    await observer.observe(next.value)
  }
}

export async function executeRun(
  request: RunRequest,
  context: RunExecutionContext,
  dependencies: RunnerDependencies = {},
): Promise<RunOutcome> {
  const environment = dependencies.environment ?? process.env
  const changeDirectory = dependencies.changeDirectory ?? ((directory) => process.chdir(directory))
  const prepare = dependencies.prepare ?? prepareSession
  const createAgent = dependencies.createAgent ?? createStrandsAgent
  const complete = dependencies.complete ?? completeSession
  const credentialValues = credentialEnvironmentValues(request, environment)
  let session: PreparedSession | undefined
  let managed: ManagedStrandsAgent | undefined
  let invocationStarted = false
  let cancelAgent: (() => void) | undefined

  try {
    throwIfCancelled(context.signal)
    changeDirectory(request.workingDirectory)
    session = await prepare(request)
    await context.emit({ type: 'session.ready', sessionId: session.sessionId, mode: session.mode })
    throwIfCancelled(context.signal)

    managed = await createAgent(request, session)
    cancelAgent = () => managed?.agent.cancel()
    context.signal.addEventListener('abort', cancelAgent, { once: true })
    throwIfCancelled(context.signal)
    await context.emit({ type: 'execution.started' })
    invocationStarted = true

    const result = await consumeAgentStream(
      managed,
      buildUserPrompt(request),
      request.limits.maxSteps,
      context,
      credentialValues,
    )
    if (context.signal.aborted || result.stopReason === 'cancelled') return cancelled(session.sessionId)

    const submission = managed.submissionResult()
    if (submission.status !== 'accepted') {
      if (result.stopReason === 'limitTurns')
        return failed(session.sessionId, 'STEP_LIMIT_REACHED', 'The agent reached its step limit.')
      if (submission.status === 'missing')
        return failed(session.sessionId, 'SUBMISSION_MISSING', 'The agent stopped without a submission.')
      if (submission.status === 'unavailable')
        return failed(
          session.sessionId,
          'SUBMISSION_UNAVAILABLE',
          'The submission channel did not return trustworthy feedback.',
        )
      return failed(session.sessionId, 'SUBMISSION_REJECTED', 'No submission was accepted by the supervisor.')
    }

    redactAgentMessages(managed.agent, credentialValues)
    throwIfCancelled(context.signal)
    await complete(session, managed.agent)
    if (context.signal.aborted) return cancelled(session.sessionId)
    const status = submission.outcome === 'result' ? 'completed' : submission.outcome
    return { status, sessionId: session.sessionId }
  } catch (error) {
    const sessionId = session?.sessionId ?? request.sessionId ?? null
    if (context.signal.aborted || (error instanceof Error && error.name === 'AbortError'))
      return cancelled(sessionId)
    if (error instanceof SessionPreparationError) return failed(sessionId, error.code, error.message)
    if (error instanceof SessionCompletionError) return failed(sessionId, error.code, error.message)
    if (error instanceof EventObservationError) return failed(sessionId, error.code, error.message)
    if (error instanceof McpInitializationError) return failed(sessionId, error.code, error.message)
    return invocationStarted
      ? failed(sessionId, 'MODEL_FAILED', 'The model or agent loop failed.')
      : failed(sessionId, 'INITIALIZATION_FAILED', 'The runner could not initialize the agent.')
  } finally {
    if (cancelAgent !== undefined) context.signal.removeEventListener('abort', cancelAgent)
    if (managed !== undefined) await managed.close().catch(() => [])
  }
}
