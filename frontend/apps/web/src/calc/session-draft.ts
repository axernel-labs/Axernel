import type { components } from '@/api/contract'
import { countOf } from './count-of'
import { firstDuplicate, VARIABLE_NAME, wholeNumber } from './form-rules'
import { listInWords } from './list-in-words'

type CreateSessionRequest = components['schemas']['CreateSessionRequest']
type AttachmentInput = components['schemas']['AttachmentInput']

/** The compute provider choice: the default, or one of the listed providers. */
export const DEFAULT_PROVIDER = 'default'

export type NamedValue = { key: string; value: string }

export type SessionDraft = {
  name: string
  agentVersionId: string
  computeProviderId: string
  /** As typed: blank inherits the provider's. */
  idleTimeout: string
  checkpointEnabled: boolean
  attachments: AttachmentInput[]
  metadata: NamedValue[]
  /** Environment variables for this session alone. */
  secrets: NamedValue[]
}

export type SessionDraftErrors = { idleTimeout?: string; metadata?: string; secrets?: string }
export type SessionDraftCheck = { ok: true; request: CreateSessionRequest } | { ok: false; errors: SessionDraftErrors }

export const blankSessionSettings = (): Omit<SessionDraft, 'agentVersionId'> => ({
  name: '',
  computeProviderId: DEFAULT_PROVIDER,
  idleTimeout: '',
  checkpointEnabled: true,
  attachments: [],
  metadata: [],
  secrets: [],
})

const filled = (rows: NamedValue[]) => rows.filter(({ key, value }) => key.trim() || value)
const toRecord = (rows: NamedValue[]) => Object.fromEntries(filled(rows).map(({ key, value }) => [key.trim(), value]))

function repeatedKey(rows: NamedValue[]): string | undefined {
  const repeated = firstDuplicate(filled(rows).map(({ key }) => key.trim()))
  return repeated && `${repeated} is set more than once`
}

function metadataProblem(rows: NamedValue[]): string | undefined {
  return filled(rows).some(({ key }) => !key.trim()) ? 'Give every label a name' : repeatedKey(rows)
}

function secretsProblem(rows: NamedValue[]): string | undefined {
  const used = filled(rows)
  if (used.some(({ key }) => !VARIABLE_NAME.test(key.trim()))) return 'A secret is named with letters, digits and underscores, and does not start with a digit'
  return used.some(({ value }) => !value) ? 'Enter a value for every secret' : repeatedKey(rows)
}

/**
 * The new session as the platform takes it. Everything optional is left out
 * when it was left blank, so the platform's own defaults apply: a generated
 * name, the default compute provider, the provider's idle timeout.
 */
export function sessionRequest(draft: SessionDraft): SessionDraftCheck {
  const providerId = draft.computeProviderId.trim()
  const idle = wholeNumber(draft.idleTimeout, 0)
  const problems: SessionDraftErrors = {
    idleTimeout: Number.isNaN(idle) ? 'Enter whole minutes, 0 or more' : undefined,
    metadata: metadataProblem(draft.metadata),
    secrets: secretsProblem(draft.secrets),
  }
  const errors = Object.fromEntries(Object.entries(problems).filter(([, problem]) => problem)) as SessionDraftErrors
  if (Object.keys(errors).length > 0) return { ok: false, errors }
  const metadata = toRecord(draft.metadata)
  const secrets = toRecord(draft.secrets)
  return {
    ok: true,
    request: {
      agentVersionId: draft.agentVersionId,
      checkpointEnabled: draft.checkpointEnabled,
      ...(draft.name.trim() ? { name: draft.name.trim() } : {}),
      ...(providerId !== DEFAULT_PROVIDER ? { computeProviderId: providerId } : {}),
      ...(idle !== null ? { computeIdleTimeoutMinutes: idle } : {}),
      ...(draft.attachments.length > 0 ? { attachments: draft.attachments } : {}),
      ...(Object.keys(metadata).length > 0 ? { metadata } : {}),
      ...(Object.keys(secrets).length > 0 ? { secrets } : {}),
    },
  }
}

/** What a closed settings group holds, so nobody has to open it to know. */
export function sessionSettingsSummary(draft: Omit<SessionDraft, 'agentVersionId'>): string {
  const metadata = filled(draft.metadata).length
  const secrets = filled(draft.secrets).length
  const changed = [
    draft.name.trim() && 'a name',
    draft.computeProviderId !== DEFAULT_PROVIDER && 'compute',
    draft.idleTimeout.trim() && 'how long to keep compute alive',
    !draft.checkpointEnabled && 'no checkpoints',
    draft.attachments.length > 0 && countOf(draft.attachments.length, 'file'),
    metadata > 0 && countOf(metadata, 'label'),
    secrets > 0 && countOf(secrets, 'secret'),
  ].filter((word): word is string => Boolean(word))
  return changed.length > 0 ? `Sets ${listInWords(changed)}` : 'Defaults'
}

/** A run's own time limit as typed, in minutes; null inherits the agent's. */
export function runTimeout(text: string): { minutes: number | null; error?: string } {
  const minutes = wholeNumber(text, 1)
  return Number.isNaN(minutes) ? { minutes: null, error: 'Enter whole minutes, 1 or more' } : { minutes }
}
