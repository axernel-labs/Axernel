import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { withRefusals } from './refusals'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { organisationPath, seg } from './scope'

export type ModelProvider = components['schemas']['ModelProvider']
export type ModelProviderCondition = components['schemas']['ModelProviderCondition']
type CreateModelProviderRequest = components['schemas']['CreateModelProviderRequest']

/** What a new provider needs. Both API formats take one credential, the key. */
export type NewModelProvider = Omit<CreateModelProviderRequest, 'credentials'> & { apiKey: string }

// The one credential key the platform reads for every API format.
const API_KEY = 'apiKey'

function providersPath(): string {
  return `${organisationPath()}/model-providers`
}

/** Platform providers and this organisation's own, told apart by `owner`. */
export async function listModelProviders(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<ModelProvider>> {
  return platformFetch<Page<ModelProvider>>(`${providersPath()}?${pageQuery(page, pageSize)}`)
}

export function listAllModelProviders(): Promise<ModelProvider[]> {
  return fetchAllPages(listModelProviders)
}

/** The key is encrypted and never returned. */
export async function createModelProvider({ apiKey, ...input }: NewModelProvider): Promise<ModelProvider> {
  const request: CreateModelProviderRequest = { ...input, credentials: { [API_KEY]: apiKey } }
  return withRefusals(
    platformFetch<ModelProvider>(providersPath(), { method: 'POST', body: JSON.stringify(request) }),
    { [APIErrorCode.already_exists]: `A model provider named ${input.name} already exists in this organisation. Pick another name.` },
  )
}

export async function renameModelProvider(providerId: string, name: string): Promise<ModelProvider> {
  return withRefusals(
    platformFetch<ModelProvider>(`${providersPath()}/${seg(providerId)}`, { method: 'PUT', body: JSON.stringify({ name }) }),
    { [APIErrorCode.already_exists]: `A model provider named ${name} already exists in this organisation. Pick another name.` },
  )
}

/** Replaces the stored key; the old one stops working once the gateway has
 *  the new one. */
export async function rotateModelProviderApiKey(providerId: string, apiKey: string): Promise<ModelProvider> {
  return platformFetch<ModelProvider>(`${providersPath()}/${seg(providerId)}/credentials`, {
    method: 'PUT',
    body: JSON.stringify({ credentials: { [API_KEY]: apiKey } }),
  })
}

/** Accepted (202) and finished in the background; the provider and its
 *  configured models leave the list. Refused with 409
 *  `model_provider_in_use` while an unfinished run uses it. */
export async function retireModelProvider(providerId: string): Promise<void> {
  await platformFetch<void>(`${providersPath()}/${seg(providerId)}`, { method: 'DELETE' })
}
