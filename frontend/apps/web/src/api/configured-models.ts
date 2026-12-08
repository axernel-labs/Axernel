import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { withRefusals } from './refusals'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { organisationPath, seg } from './scope'

export type ConfiguredModel = components['schemas']['ConfiguredModel']
export type CreateConfiguredModelRequest = components['schemas']['CreateConfiguredModelRequest']
export type ModelPricing = components['schemas']['ModelPricing']

function modelsPath(): string {
  return `${organisationPath()}/configured-models`
}

/** Platform models and this organisation's own, told apart by `owner`. */
export async function listConfiguredModels(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<ConfiguredModel>> {
  return platformFetch<Page<ConfiguredModel>>(`${modelsPath()}?${pageQuery(page, pageSize)}`)
}

export function listAllConfiguredModels(): Promise<ConfiguredModel[]> {
  return fetchAllPages(listConfiguredModels)
}

export async function createConfiguredModel(input: CreateConfiguredModelRequest): Promise<ConfiguredModel> {
  return withRefusals(
    platformFetch<ConfiguredModel>(modelsPath(), { method: 'POST', body: JSON.stringify(input) }),
    { [APIErrorCode.already_exists]: `A configured model named ${input.name} already exists in this organisation. Pick another name.` },
  )
}

export async function getConfiguredModel(modelId: string): Promise<ConfiguredModel> {
  return platformFetch<ConfiguredModel>(`${modelsPath()}/${seg(modelId)}`)
}

export async function updateConfiguredModelPricing(modelId: string, pricing: ModelPricing): Promise<ConfiguredModel> {
  return platformFetch<ConfiguredModel>(`${modelsPath()}/${seg(modelId)}/pricing`, { method: 'PUT', body: JSON.stringify(pricing) })
}

/** Refused with 409 `configured_model_in_use` while an unfinished run uses it. */
export async function retireConfiguredModel(modelId: string): Promise<void> {
  await platformFetch<void>(`${modelsPath()}/${seg(modelId)}`, { method: 'DELETE' })
}
