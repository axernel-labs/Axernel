import type { components } from './contract'
import { platformFetch } from './client'
import { projectPath } from './scope'

export type ProjectUsage = components['schemas']['ProjectUsage']
export type UsageTotals = components['schemas']['ProjectUsageTotals']

/** `from` is a UTC `YYYY-MM-DD`, that day included. */
export type ProjectUsageFilter = { from?: string; agentId?: string }

export function getProjectUsage({ from, agentId }: ProjectUsageFilter): Promise<ProjectUsage> {
  const params = new URLSearchParams()
  if (from) params.set('from', from)
  if (agentId) params.set('agentId', agentId)
  const query = params.toString()
  return platformFetch<ProjectUsage>(`${projectPath()}/usage${query ? `?${query}` : ''}`)
}
