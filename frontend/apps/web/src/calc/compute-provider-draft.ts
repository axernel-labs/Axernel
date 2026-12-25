import { ComputeProviderType } from '@/api/contract'
import type { CreateComputeProviderRequest } from '@/api/compute-providers'
import { isHttpUrl, wholeNumber } from './form-rules'
import { missingSentence } from './list-in-words'

// Modal lifetime limit and Axernel's keep-alive default (`internal/models/compute_provider.go`).
export const MODAL_MAX_LIFETIME_MINUTES = 24 * 60
export const MODAL_DEFAULT_IDLE_TIMEOUT_MINUTES = 10

export type ComputeProviderDraft = {
  name: string
  type: ComputeProviderType | ''
  dockerHost: string
  dockerNetwork: string
  preloadImages: boolean
  modalAppName: string
  modalEnvironment: string
  modalTokenId: string
  modalTokenSecret: string
  openSandboxBaseUrl: string
  openSandboxApiKey: string
  maxLifetimeMinutes: string
  idleTimeoutMinutes: string
}

export const DOCKER_HOST_NOT_UNIX = 'The Docker host must be a local Unix socket, such as unix:///var/run/docker.sock'
export const OPEN_SANDBOX_URL_NOT_HTTP = 'The OpenSandbox base URL must start with http:// or https://'
export const LIFETIME_NOT_WHOLE = 'Use whole minutes. Set the maximum lifetime to at least 1 and the keep-alive duration to 0 or more.'
export const MODAL_LIFETIME_TOO_LONG = `Modal sandboxes run at most ${MODAL_MAX_LIFETIME_MINUTES} minutes`
export const IDLE_NOT_BELOW_LIFETIME = 'The keep-alive duration must be shorter than the maximum lifetime.'

export const emptyComputeProviderDraft = (): ComputeProviderDraft => ({
  name: '', type: '', dockerHost: '', dockerNetwork: '', preloadImages: false, modalAppName: '', modalEnvironment: '', modalTokenId: '',
  modalTokenSecret: '', openSandboxBaseUrl: '', openSandboxApiKey: '', maxLifetimeMinutes: '', idleTimeoutMinutes: '',
})

export function keepAlivePlaceholder(draft: ComputeProviderDraft): string {
  if (draft.type !== ComputeProviderType.modal) return '0'
  const lifetime = wholeNumber(draft.maxLifetimeMinutes, 1)
  if (lifetime !== null && lifetime <= MODAL_DEFAULT_IDLE_TIMEOUT_MINUTES) return '0'
  return String(MODAL_DEFAULT_IDLE_TIMEOUT_MINUTES)
}

// What each type asks for beyond the name, as the words of a sentence.
function missingFor(draft: ComputeProviderDraft): string[] {
  switch (draft.type) {
    case ComputeProviderType.docker:
      return draft.dockerHost.trim() ? [] : ['a Docker host']
    case ComputeProviderType.modal:
      return [
        ...(draft.modalAppName.trim() ? [] : ['an app name']),
        ...(draft.modalTokenId.trim() ? [] : ['a token id']),
        ...(draft.modalTokenSecret.trim() ? [] : ['a token secret']),
      ]
    case ComputeProviderType.opensandbox:
      return [...(draft.openSandboxBaseUrl.trim() ? [] : ['a base URL']), ...(draft.openSandboxApiKey.trim() ? [] : ['an API key'])]
    case '':
      return []
  }
}

function isUnixSocket(host: string): boolean {
  try {
    const address = new URL(host.trim())
    return address.protocol === 'unix:' && address.host === '' && address.pathname.length > 1 && !address.search && !address.hash
  } catch {
    return false
  }
}

export function computeProviderProblem(draft: ComputeProviderDraft): string | null {
  const unpicked = draft.type ? null : 'Pick a type'
  const missing = missingSentence('Enter', [...(draft.name.trim() ? [] : ['a name']), ...missingFor(draft)])
  if (unpicked || missing) return [unpicked, missing].filter(Boolean).join('. ')
  if (draft.type === ComputeProviderType.docker && !isUnixSocket(draft.dockerHost)) return DOCKER_HOST_NOT_UNIX
  if (draft.type === ComputeProviderType.opensandbox && !isHttpUrl(draft.openSandboxBaseUrl)) return OPEN_SANDBOX_URL_NOT_HTTP
  const lifetime = wholeNumber(draft.maxLifetimeMinutes, 1)
  const idle = wholeNumber(draft.idleTimeoutMinutes, 0)
  if (Number.isNaN(lifetime) || Number.isNaN(idle)) return LIFETIME_NOT_WHOLE
  if (draft.type === ComputeProviderType.modal && lifetime !== null && lifetime > MODAL_MAX_LIFETIME_MINUTES) return MODAL_LIFETIME_TOO_LONG
  if (lifetime !== null && idle !== null && idle >= lifetime) return IDLE_NOT_BELOW_LIFETIME
  return null
}

function configuration(draft: ComputeProviderDraft): Pick<CreateComputeProviderRequest, 'configuration' | 'credentials'> {
  switch (draft.type as ComputeProviderType) {
    case ComputeProviderType.docker:
      return { configuration: { docker: { host: draft.dockerHost.trim(), ...(draft.dockerNetwork.trim() ? { network: draft.dockerNetwork.trim() } : {}) } } }
    case ComputeProviderType.modal:
      return {
        configuration: { modal: { appName: draft.modalAppName.trim(), ...(draft.modalEnvironment.trim() ? { environment: draft.modalEnvironment.trim() } : {}) } },
        credentials: { tokenId: draft.modalTokenId.trim(), tokenSecret: draft.modalTokenSecret.trim() },
      }
    case ComputeProviderType.opensandbox:
      return { configuration: { opensandbox: { baseUrl: draft.openSandboxBaseUrl.trim() } }, credentials: { apiKey: draft.openSandboxApiKey.trim() } }
  }
}

/** Docker pulls an environment's image ahead of time and Modal builds it; other types start from the image as it is. */
export function preloadsImages(type: ComputeProviderDraft['type']): boolean {
  return type === ComputeProviderType.docker || type === ComputeProviderType.modal
}

/** Blank limits are left out: no lifetime limit, and the platform's own idle
 *  default (Modal: 10 minutes). */
export function toCreateComputeProvider(draft: ComputeProviderDraft): CreateComputeProviderRequest {
  const lifetime = wholeNumber(draft.maxLifetimeMinutes, 1)
  const idle = wholeNumber(draft.idleTimeoutMinutes, 0)
  return {
    name: draft.name.trim(),
    type: draft.type as ComputeProviderType,
    ...configuration(draft),
    preloadImages: preloadsImages(draft.type) && draft.preloadImages,
    ...(lifetime !== null ? { maxLifetimeMinutes: lifetime } : {}),
    ...(idle !== null ? { idleTimeoutMinutes: idle } : {}),
  }
}
