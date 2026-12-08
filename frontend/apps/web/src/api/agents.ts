import type { components } from './contract'
import { platformFetch } from './client'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { projectPath, seg } from './scope'

export type Agent = components['schemas']['Agent']
export type AgentVersion = components['schemas']['AgentVersion']
export type AgentSpec = components['schemas']['AgentSpec']
export type CreateAgentRequest = components['schemas']['CreateAgentRequest']
export type UpdateAgentRequest = components['schemas']['UpdateAgentRequest']
export type AgentSkillBundle = components['schemas']['AgentSkillBundle']
export type AgentMCPConnection = components['schemas']['AgentMCPConnection']
export type EnvironmentSecret = components['schemas']['EnvironmentSecret']
export type AgentArtifactRequirement = components['schemas']['AgentArtifactRequirement']

function agentsPath(): string {
  return `${projectPath()}/agents`
}

export async function listAgents(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<Agent>> {
  return platformFetch<Page<Agent>>(`${agentsPath()}?${pageQuery(page, pageSize)}`)
}

/** Every agent of the project, for a picker that needs every name. */
export function listAllAgents(): Promise<Agent[]> {
  return fetchAllPages(listAgents)
}

export async function createAgent(input: CreateAgentRequest): Promise<Agent> {
  return platformFetch<Agent>(agentsPath(), { method: 'POST', body: JSON.stringify(input) })
}

export async function getAgent(agentId: string): Promise<Agent> {
  return platformFetch<Agent>(`${agentsPath()}/${seg(agentId)}`)
}

/** Saves a new version. `baseVersion` is the `currentVersion.version` the
 *  edit started from; a stale one is refused with 409 `conflict`. */
export async function updateAgent(agentId: string, input: UpdateAgentRequest): Promise<Agent> {
  return platformFetch<Agent>(`${agentsPath()}/${seg(agentId)}`, { method: 'PUT', body: JSON.stringify(input) })
}

export async function listAgentVersions(agentId: string, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<AgentVersion>> {
  return platformFetch<Page<AgentVersion>>(`${agentsPath()}/${seg(agentId)}/versions?${pageQuery(page, pageSize)}`)
}

export function listAllAgentVersions(agentId: string): Promise<AgentVersion[]> {
  return fetchAllPages((page, pageSize) => listAgentVersions(agentId, page, pageSize))
}

export async function getAgentVersion(agentId: string, versionId: string): Promise<AgentVersion> {
  return platformFetch<AgentVersion>(`${agentsPath()}/${seg(agentId)}/versions/${seg(versionId)}`)
}
