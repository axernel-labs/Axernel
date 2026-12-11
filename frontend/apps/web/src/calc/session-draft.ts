import type { components } from '@/api/contract'

type CreateSessionRequest = components['schemas']['CreateSessionRequest']
type AttachmentInput = components['schemas']['AttachmentInput']

/** The compute provider choice: the default, or a provider by id. */
export const DEFAULT_PROVIDER = 'default'

export type SessionDraft = {
  name: string
  agentVersionId: string
  computeProviderId: string
  /** As typed: blank inherits the provider's. */
  idleTimeout: string
  checkpointEnabled: boolean
  attachments: AttachmentInput[]
}

export type SessionDraftCheck = { ok: true; request: CreateSessionRequest } | { ok: false; errors: { computeProviderId?: string; idleTimeout?: string } }

/**
 * The new session as the platform takes it. Everything optional is left out
 * when it was left blank, so the platform's own defaults apply: a generated
 * name, the default compute provider, the provider's idle timeout.
 */
export function sessionRequest(draft: SessionDraft): SessionDraftCheck {
  const errors: { computeProviderId?: string; idleTimeout?: string } = {}
  const providerId = draft.computeProviderId.trim()
  if (providerId === '') errors.computeProviderId = 'Enter the compute provider id, or pick the default'
  const idle = draft.idleTimeout.trim()
  if (idle !== '' && !/^\d+$/.test(idle)) errors.idleTimeout = 'Enter whole minutes, 0 or more'
  if (errors.computeProviderId || errors.idleTimeout) return { ok: false, errors }
  return {
    ok: true,
    request: {
      agentVersionId: draft.agentVersionId,
      checkpointEnabled: draft.checkpointEnabled,
      ...(draft.name.trim() ? { name: draft.name.trim() } : {}),
      ...(providerId !== DEFAULT_PROVIDER ? { computeProviderId: providerId } : {}),
      ...(idle !== '' ? { computeIdleTimeoutMinutes: Number(idle) } : {}),
      ...(draft.attachments.length > 0 ? { attachments: draft.attachments } : {}),
    },
  }
}
