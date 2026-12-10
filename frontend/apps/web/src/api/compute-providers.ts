import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { withRefusals } from './refusals'
import { organisationPath, seg } from './scope'

export type ComputeProvider = components['schemas']['ComputeProvider']
export type CreateComputeProviderRequest = components['schemas']['CreateComputeProviderRequest']
type RenameComputeProviderRequest = components['schemas']['RenameComputeProviderRequest']
type RotateComputeProviderCredentialsRequest = components['schemas']['RotateComputeProviderCredentialsRequest']

function providersPath(): string {
  return `${organisationPath()}/compute-providers`
}

function duplicateNameMessage(name: string): string {
  return `A compute provider named ${name} already exists in this organisation. Pick another name.`
}

async function listComputeProviders(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<ComputeProvider>> {
  return platformFetch<Page<ComputeProvider>>(`${providersPath()}?${pageQuery(page, pageSize)}`)
}

export function listAllComputeProviders(): Promise<ComputeProvider[]> {
  return fetchAllPages(listComputeProviders)
}

/** Credentials are stored and never returned. Omit them for local Docker. */
export async function createComputeProvider(input: CreateComputeProviderRequest): Promise<ComputeProvider> {
  return withRefusals(
    platformFetch<ComputeProvider>(providersPath(), { method: 'POST', body: JSON.stringify(input) }),
    { [APIErrorCode.already_exists]: duplicateNameMessage(input.name) },
  )
}

export async function getComputeProvider(providerId: string): Promise<ComputeProvider> {
  return platformFetch<ComputeProvider>(`${providersPath()}/${seg(providerId)}`)
}

export async function renameComputeProvider(providerId: string, name: string): Promise<ComputeProvider> {
  const input: RenameComputeProviderRequest = { name }
  return withRefusals(
    platformFetch<ComputeProvider>(`${providersPath()}/${seg(providerId)}`, { method: 'PUT', body: JSON.stringify(input) }),
    { [APIErrorCode.already_exists]: duplicateNameMessage(name) },
  )
}

/** The platform checks Modal credentials with Modal before it saves them. */
export async function rotateComputeProviderCredentials(providerId: string, credentials: Record<string, string>): Promise<ComputeProvider> {
  const input: RotateComputeProviderCredentialsRequest = { credentials }
  return platformFetch<ComputeProvider>(`${providersPath()}/${seg(providerId)}/credentials`, { method: 'PUT', body: JSON.stringify(input) })
}
