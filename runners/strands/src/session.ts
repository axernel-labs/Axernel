import { randomUUID } from 'node:crypto'
import { mkdir, stat } from 'node:fs/promises'
import path from 'node:path'

import { SessionManager, type Agent } from '@strands-agents/sdk'
import { LocalFileStorage } from '@strands-agents/sdk/storage'
import { z } from 'zod'

import type { RunRequest } from './protocol/request.js'
import { sessionIdSchema } from './protocol/values.js'
import { loadSelectedSkills, type SelectedSkills, type SkillIdentity } from './skills.js'

const MANIFEST_SCHEMA_VERSION = 1
const RUNNER_VERSION = '0.1.0'
const SDK_VERSION = '1.17.0'
const HARNESS_VERSION = '0.1.0'
const MAX_ID_ATTEMPTS = 16

export const RUNNER_AGENT_ID = 'axernel-agent'

const manifestSchema = z.strictObject({
  schemaVersion: z.number().int(),
  runnerVersion: z.string(),
  sdkVersion: z.string(),
  harnessVersion: z.string(),
  sessionId: sessionIdSchema,
  agentId: sessionIdSchema,
  state: z.enum(['in_progress', 'completed']),
  updatedAt: z.iso.datetime(),
  skills: z.array(z.strictObject({ name: z.string(), sha256: z.string() })).optional(),
})

type SessionErrorCode =
  | 'SESSION_NOT_FOUND'
  | 'SESSION_INCOMPATIBLE'
  | 'SESSION_CORRUPT'
  | 'SESSION_INCOMPLETE'
  | 'INITIALIZATION_FAILED'

export class SessionPreparationError extends Error {
  readonly code: SessionErrorCode

  constructor(code: SessionErrorCode, message: string, options?: ErrorOptions) {
    super(message, options)
    this.name = 'SessionPreparationError'
    this.code = code
  }
}

export class SessionCompletionError extends Error {
  readonly code = 'SESSION_SAVE_FAILED' as const

  constructor(message: string, options?: ErrorOptions) {
    super(message, options)
    this.name = 'SessionCompletionError'
  }
}

export type PreparedSession = {
  readonly sessionId: string
  readonly mode: 'fresh' | 'resumed'
  readonly agentId: typeof RUNNER_AGENT_ID
  readonly storage: LocalFileStorage
  readonly sessionManager: SessionManager
} & SelectedSkills

type SessionDependencies = {
  readonly createSessionId?: () => string
  readonly now?: () => Date
}

function isFileExistsError(error: unknown): boolean {
  return typeof error === 'object' && error !== null && 'code' in error && error.code === 'EEXIST'
}

function sessionRoot(sessionDirectory: string, sessionId: string): string {
  return path.join(sessionDirectory, sessionId)
}

function latestSnapshotKey(sessionId: string): string {
  return `session/${sessionId}/scopes/agent/${RUNNER_AGENT_ID}/snapshots/snapshot_latest.json`
}

function manifest(
  now: () => Date,
  sessionId: string,
  state: 'in_progress' | 'completed',
  skills: readonly SkillIdentity[],
) {
  return {
    schemaVersion: MANIFEST_SCHEMA_VERSION,
    runnerVersion: RUNNER_VERSION,
    sdkVersion: SDK_VERSION,
    harnessVersion: HARNESS_VERSION,
    sessionId,
    agentId: RUNNER_AGENT_ID,
    state,
    updatedAt: now().toISOString(),
    skills,
  }
}

async function writeManifest(
  storage: LocalFileStorage,
  now: () => Date,
  sessionId: string,
  state: 'in_progress' | 'completed',
  skills: readonly SkillIdentity[],
): Promise<void> {
  await storage.write(
    'manifest.json',
    new TextEncoder().encode(JSON.stringify(manifest(now, sessionId, state, skills))),
  )
}

function prepared(
  sessionId: string,
  mode: 'fresh' | 'resumed',
  storage: LocalFileStorage,
  selectedSkills: SelectedSkills,
): PreparedSession {
  return {
    sessionId,
    mode,
    agentId: RUNNER_AGENT_ID,
    storage,
    sessionManager: new SessionManager({ sessionId, storage, saveLatestOn: 'trigger' }),
    ...selectedSkills,
  }
}

async function prepareFresh(
  sessionDirectory: string,
  createSessionId: () => string,
  now: () => Date,
  selectedSkills: SelectedSkills,
): Promise<PreparedSession> {
  await mkdir(sessionDirectory, { recursive: true, mode: 0o700 })

  for (let attempt = 0; attempt < MAX_ID_ATTEMPTS; attempt += 1) {
    const parsedId = sessionIdSchema.safeParse(createSessionId())
    if (!parsedId.success)
      throw new SessionPreparationError('INITIALIZATION_FAILED', 'Generated session ID is invalid')

    const root = sessionRoot(sessionDirectory, parsedId.data)
    try {
      await mkdir(root, { mode: 0o700 })
    } catch (error) {
      if (isFileExistsError(error)) continue
      throw new SessionPreparationError('INITIALIZATION_FAILED', 'Could not create session storage', {
        cause: error,
      })
    }

    const storage = new LocalFileStorage(root)
    try {
      await writeManifest(storage, now, parsedId.data, 'in_progress', selectedSkills.identities)
    } catch (error) {
      throw new SessionPreparationError('INITIALIZATION_FAILED', 'Could not initialize session storage', {
        cause: error,
      })
    }
    return prepared(parsedId.data, 'fresh', storage, selectedSkills)
  }

  throw new SessionPreparationError('INITIALIZATION_FAILED', 'Could not allocate a unique session ID')
}

async function prepareResume(
  sessionDirectory: string,
  sessionId: string,
  now: () => Date,
  selectedSkills: SelectedSkills,
): Promise<PreparedSession> {
  const root = sessionRoot(sessionDirectory, sessionId)
  try {
    if (!(await stat(root)).isDirectory())
      throw new SessionPreparationError('SESSION_NOT_FOUND', 'Saved session state was not found')
  } catch (error) {
    if (error instanceof SessionPreparationError) throw error
    if (typeof error === 'object' && error !== null && 'code' in error && error.code === 'ENOENT')
      throw new SessionPreparationError('SESSION_NOT_FOUND', 'Saved session state was not found')
    throw new SessionPreparationError('SESSION_CORRUPT', 'Saved session storage could not be read', {
      cause: error,
    })
  }

  const storage = new LocalFileStorage(root)
  const bytes = await storage.read('manifest.json')
  if (bytes === null)
    throw new SessionPreparationError('SESSION_NOT_FOUND', 'Saved session manifest was not found')

  let decoded: unknown
  try {
    decoded = JSON.parse(new TextDecoder('utf-8', { fatal: true }).decode(bytes)) as unknown
  } catch (error) {
    throw new SessionPreparationError('SESSION_CORRUPT', 'Saved session manifest is corrupt', {
      cause: error,
    })
  }
  const parsed = manifestSchema.safeParse(decoded)
  if (!parsed.success)
    throw new SessionPreparationError('SESSION_CORRUPT', 'Saved session manifest is invalid')

  const saved = parsed.data
  if (
    saved.schemaVersion !== MANIFEST_SCHEMA_VERSION ||
    saved.runnerVersion !== RUNNER_VERSION ||
    saved.sdkVersion !== SDK_VERSION ||
    saved.harnessVersion !== HARNESS_VERSION ||
    saved.sessionId !== sessionId ||
    saved.agentId !== RUNNER_AGENT_ID
  )
    throw new SessionPreparationError(
      'SESSION_INCOMPATIBLE',
      'Saved session is incompatible with this runner',
    )
  if (JSON.stringify(saved.skills ?? []) !== JSON.stringify(selectedSkills.identities))
    throw new SessionPreparationError('SESSION_INCOMPATIBLE', 'Selected skills differ from the saved session')
  if (saved.state !== 'completed')
    throw new SessionPreparationError('SESSION_INCOMPLETE', 'Saved session did not complete its previous run')
  if ((await storage.read(latestSnapshotKey(sessionId))) === null)
    throw new SessionPreparationError('SESSION_NOT_FOUND', 'Saved native session snapshot was not found')

  await writeManifest(storage, now, sessionId, 'in_progress', selectedSkills.identities)
  return prepared(sessionId, 'resumed', storage, selectedSkills)
}

export async function prepareSession(
  request: RunRequest,
  dependencies: SessionDependencies = {},
): Promise<PreparedSession> {
  const createSessionId = dependencies.createSessionId ?? randomUUID
  const now = dependencies.now ?? (() => new Date())
  let selectedSkills: SelectedSkills
  try {
    selectedSkills = await loadSelectedSkills(request.configuration.skills ?? [])
  } catch (error) {
    throw new SessionPreparationError(
      request.sessionId === undefined ? 'INITIALIZATION_FAILED' : 'SESSION_INCOMPATIBLE',
      'Selected skills could not be loaded',
      { cause: error },
    )
  }
  return request.sessionId === undefined
    ? prepareFresh(request.sessionDirectory, createSessionId, now, selectedSkills)
    : prepareResume(request.sessionDirectory, request.sessionId, now, selectedSkills)
}

export async function completeSession(
  session: PreparedSession,
  agent: Agent,
  dependencies: Pick<SessionDependencies, 'now'> = {},
): Promise<void> {
  const now = dependencies.now ?? (() => new Date())
  try {
    await session.sessionManager.saveSnapshot({ target: agent, isLatest: true })
    await writeManifest(session.storage, now, session.sessionId, 'completed', session.identities)
  } catch (error) {
    throw new SessionCompletionError('Could not save the completed session', { cause: error })
  }
}
