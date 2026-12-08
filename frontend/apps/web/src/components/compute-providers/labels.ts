import { ComputeProviderType } from '@/api/contract'
import type { ComputeProvider } from '@/api/compute-providers'
import { formatDuration } from '@/calc/format-duration'

export const TYPE_LABEL: Record<ComputeProviderType, string> = {
  [ComputeProviderType.docker]: 'Docker',
  [ComputeProviderType.modal]: 'Modal',
  [ComputeProviderType.opensandbox]: 'OpenSandbox',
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
