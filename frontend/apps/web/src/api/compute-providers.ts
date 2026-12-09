import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { withRefusals } from './refusals'
import { organisationPath, seg } from './scope'

export type ComputeProvider = components['schemas']['ComputeProvider']
export type CreateComputeProviderRequest = components['schemas']['CreateComputeProviderRequest']

function providersPath(): string {
  return `${organisationPath()}/compute-providers`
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
    { [APIErrorCode.already_exists]: `A compute provider named ${input.name} already exists in this organisation. Pick another name.` },
  )
}

export async function getComputeProvider(providerId: string): Promise<ComputeProvider> {
  return platformFetch<ComputeProvider>(`${providersPath()}/${seg(providerId)}`)
}
