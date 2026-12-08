import type { components } from './contract'
import { platformFetch } from './client'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { projectPath, seg } from './scope'

export type Environment = components['schemas']['Environment']
export type EnvironmentVersion = components['schemas']['EnvironmentVersion']
export type EnvironmentSpec = components['schemas']['EnvironmentSpec']
export type CreateEnvironmentRequest = components['schemas']['CreateEnvironmentRequest']
export type UpdateEnvironmentRequest = components['schemas']['UpdateEnvironmentRequest']
export type EnvironmentTool = components['schemas']['EnvironmentTool']

function environmentsPath(): string {
  return `${projectPath()}/environments`
}

/** Platform environments and this project's own, told apart by `owner`. */
export async function listEnvironments(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<Environment>> {
  return platformFetch<Page<Environment>>(`${environmentsPath()}?${pageQuery(page, pageSize)}`)
}

export function listAllEnvironments(): Promise<Environment[]> {
  return fetchAllPages(listEnvironments)
}

export async function createEnvironment(input: CreateEnvironmentRequest): Promise<Environment> {
  return platformFetch<Environment>(environmentsPath(), { method: 'POST', body: JSON.stringify(input) })
}

export async function getEnvironment(environmentId: string): Promise<Environment> {
  return platformFetch<Environment>(`${environmentsPath()}/${seg(environmentId)}`)
}

/** Saves a new version. A stale `baseVersion` is refused with 409 `conflict`. */
export async function updateEnvironment(environmentId: string, input: UpdateEnvironmentRequest): Promise<Environment> {
  return platformFetch<Environment>(`${environmentsPath()}/${seg(environmentId)}`, { method: 'PUT', body: JSON.stringify(input) })
}

export async function listEnvironmentVersions(environmentId: string, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<EnvironmentVersion>> {
  return platformFetch<Page<EnvironmentVersion>>(`${environmentsPath()}/${seg(environmentId)}/versions?${pageQuery(page, pageSize)}`)
}

export function listAllEnvironmentVersions(environmentId: string): Promise<EnvironmentVersion[]> {
  return fetchAllPages((page, pageSize) => listEnvironmentVersions(environmentId, page, pageSize))
}

export async function getEnvironmentVersion(environmentId: string, versionId: string): Promise<EnvironmentVersion> {
  return platformFetch<EnvironmentVersion>(`${environmentsPath()}/${seg(environmentId)}/versions/${seg(versionId)}`)
}

/** Every environment the project can use, each with all its versions: an
 *  agent pins a version id, which only a version list can name. */
export async function listAllEnvironmentsWithVersions(): Promise<{ environment: Environment; versions: EnvironmentVersion[] }[]> {
  const environments = await listAllEnvironments()
  return Promise.all(environments.map(async (environment) => ({ environment, versions: await listAllEnvironmentVersions(environment.id) })))
}
