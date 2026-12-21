import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { withRefusals, type Refusals } from './refusals'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { projectPath, seg } from './scope'

export type Secret = components['schemas']['Secret']
export type SecretVersion = components['schemas']['SecretVersion']
export type CreateSecretRequest = components['schemas']['CreateSecretRequest']
export type UpdateSecretRequest = components['schemas']['UpdateSecretRequest']

function secretsPath(): string {
  return `${projectPath()}/secrets`
}

// The refusals a person can act on, reworded with what to do next.
const REFUSALS: Refusals = {
  [APIErrorCode.already_exists]: 'A secret with this name already exists in the project. Pick another name.',
  [APIErrorCode.conflict]: 'Someone saved this secret while you were editing. Close and open it again to edit the newest version.',
  [APIErrorCode.secret_in_use]: 'A current agent version or an open session uses this secret. Update the agent or close the affected sessions before deleting it.',
}

/** Values are never returned: a secret reads as its name and key names. */
export async function listSecrets(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<Secret>> {
  return platformFetch<Page<Secret>>(`${secretsPath()}?${pageQuery(page, pageSize)}`)
}

export function listAllSecrets(): Promise<Secret[]> {
  return fetchAllPages(listSecrets)
}

export async function createSecret(input: CreateSecretRequest): Promise<Secret> {
  return withRefusals(platformFetch<Secret>(secretsPath(), { method: 'POST', body: JSON.stringify(input) }), REFUSALS)
}

/** New `data` saves a new version; without it only the name and description
 *  change. A stale `baseVersion` is refused with 409 `conflict`. */
export async function updateSecret(secretId: string, input: UpdateSecretRequest): Promise<Secret> {
  return withRefusals(platformFetch<Secret>(`${secretsPath()}/${seg(secretId)}`, { method: 'PUT', body: JSON.stringify(input) }), REFUSALS)
}

/** Refused with 409 `secret_in_use` while an agent binds it. */
export async function deleteSecret(secretId: string): Promise<void> {
  await withRefusals(platformFetch<void>(`${secretsPath()}/${seg(secretId)}`, { method: 'DELETE' }), REFUSALS)
}

export async function listSecretVersions(secretId: string, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<SecretVersion>> {
  return platformFetch<Page<SecretVersion>>(`${secretsPath()}/${seg(secretId)}/versions?${pageQuery(page, pageSize)}`)
}

export function listAllSecretVersions(secretId: string): Promise<SecretVersion[]> {
  return fetchAllPages((page, pageSize) => listSecretVersions(secretId, page, pageSize))
}
