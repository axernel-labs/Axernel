import { ComputeProviderOwner, ComputeProviderType } from '@/api/contract'
import type { ComputeProvider } from '@/api/compute-providers'
import { formatDuration } from '@/calc/format-duration'

/** A platform provider is shared by every organisation, including the built-in
 *  Docker one a fresh installation seeds, and is not this one's to change. */
export const isPlatformOwned = (provider: { owner: string }) => provider.owner === ComputeProviderOwner.COMPUTE_PROVIDER_OWNER_PLATFORM

export const ownerLabel = (provider: { owner: string }) => (isPlatformOwned(provider) ? 'Platform' : 'Organisation')

export const TYPE_LABEL: Record<ComputeProviderType, string> = {
  [ComputeProviderType.docker]: 'Docker',
  [ComputeProviderType.modal]: 'Modal',
  [ComputeProviderType.opensandbox]: 'OpenSandbox',
}

type CredentialField = { key: string; label: string; missing: string; hint?: string }

/** What each type signs in with. Docker takes no credentials. */
export const CREDENTIAL_FIELDS: Record<ComputeProviderType, CredentialField[]> = {
  [ComputeProviderType.docker]: [],
  [ComputeProviderType.modal]: [
    { key: 'tokenId', label: 'Token id', missing: 'a token id' },
    {
      key: 'tokenSecret', label: 'Token secret', missing: 'a token secret',
      hint: 'From the same Modal workspace, so running sandboxes stay reachable',
    },
  ],
  [ComputeProviderType.opensandbox]: [{ key: 'apiKey', label: 'API key', missing: 'an API key' }],
}

/** The one address that says where its sandboxes run. */
export function whereItRuns(provider: ComputeProvider): string {
  const { docker, modal, opensandbox } = provider.configuration
  if (docker) return docker.host
  if (modal) return modal.environment ? `${modal.appName} (${modal.environment})` : modal.appName
  return opensandbox?.baseUrl ?? ''
}

export const lifetimeLabel = (minutes?: number) => (minutes === undefined ? 'No limit' : formatDuration(minutes * 60))

/** Zero turns idle deletion off; absent means no configured timeout. */
export const idleLabel = (minutes?: number) => (minutes === undefined ? 'Not set' : minutes === 0 ? 'Off' : formatDuration(minutes * 60))
