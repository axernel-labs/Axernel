import { APIErrorCode, type components } from './contract'
import { platformFetch, PlatformRequestError } from './client'
import { withRefusals } from './refusals'
import { getCurrentOrganisationId, organisationPath, seg } from './scope'

export type ComputeProvider = components['schemas']['ComputeProvider']
export type CreateComputeProviderRequest = components['schemas']['CreateComputeProviderRequest']

// ponytail: the API has no list endpoint for compute providers yet, so this
// browser remembers the ids of the ones it created or looked up, per
// organisation, and reads each back. Ids only: they are not secrets.

function providersPath(): string {
  return `${organisationPath()}/compute-providers`
}

function rememberedKey(): string {
  return `axernel.computeProviders.${getCurrentOrganisationId()}`
}

function rememberedIds(): string[] {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(rememberedKey()) ?? '[]')
    return Array.isArray(stored) ? stored.filter((id): id is string => typeof id === 'string') : []
  } catch {
    return []
  }
}

function storeIds(ids: string[]): void {
  localStorage.setItem(rememberedKey(), JSON.stringify(ids))
}

function remember(id: string): void {
  storeIds([id, ...rememberedIds().filter((known) => known !== id)])
}

/** Takes it off this browser's list; the provider itself is untouched. */
export function forgetComputeProvider(id: string): void {
  storeIds(rememberedIds().filter((known) => known !== id))
}

const isGone = (error: unknown) => error instanceof PlatformRequestError && error.code === APIErrorCode.not_found

/** The providers this browser created or looked up, newest first. One the
 *  platform no longer has is forgotten rather than reported. */
export async function listRememberedComputeProviders(): Promise<ComputeProvider[]> {
  const ids = rememberedIds()
  const results = await Promise.allSettled(ids.map(getComputeProvider))
  const failure = results.find((result) => result.status === 'rejected' && !isGone(result.reason))
  if (failure?.status === 'rejected') throw failure.reason
  results.forEach((result, index) => {
    if (result.status === 'rejected') forgetComputeProvider(ids[index])
  })
  return results.flatMap((result) => (result.status === 'fulfilled' ? [result.value] : []))
}

/** Credentials are stored and never returned. Omit them for local Docker.
 *  The new provider joins this browser's list. */
export async function createComputeProvider(input: CreateComputeProviderRequest): Promise<ComputeProvider> {
  const provider = await withRefusals(
    platformFetch<ComputeProvider>(providersPath(), { method: 'POST', body: JSON.stringify(input) }),
    { [APIErrorCode.already_exists]: `A compute provider named ${input.name} already exists in this organisation. Pick another name.` },
  )
  remember(provider.id)
  return provider
}

export async function getComputeProvider(providerId: string): Promise<ComputeProvider> {
  return platformFetch<ComputeProvider>(`${providersPath()}/${seg(providerId)}`)
}

/** Reads one by id and adds it to this browser's list. */
export async function lookUpComputeProvider(providerId: string): Promise<ComputeProvider> {
  try {
    const provider = await getComputeProvider(providerId)
    remember(provider.id)
    return provider
  } catch (error) {
    if (!isGone(error)) throw error
    throw new PlatformRequestError(`No compute provider in this organisation has the id ${providerId}`, 404, APIErrorCode.not_found)
  }
}
