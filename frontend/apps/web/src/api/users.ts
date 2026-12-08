import type { components } from './contract'
import { platformFetch } from './client'
import { mapOrganisationMembership, type OrganisationMembership } from './mappers/organisation'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { seg } from './scope'

export type User = components['schemas']['User']
export type APIToken = components['schemas']['APIToken']
export type APITokenGrants = components['schemas']['APITokenGrants']
export type CreateAPITokenRequest = components['schemas']['CreateAPITokenRequest']
export type CreatedAPIToken = components['schemas']['CreatedAPIToken']
type ChangePasswordRequest = components['schemas']['ChangePasswordRequest']
type CurrentUserOrganisationList = components['schemas']['CurrentUserOrganisationList']

export type { OrganisationMembership }

const CURRENT = '/api/v1/users/current'

/** The signed-in person, read fresh rather than from what sign-in stored. */
export async function getCurrentUser(): Promise<User> {
  return platformFetch<User>(CURRENT)
}

/** The platform revokes every login session and clears the cookies, so the
 *  person signs in again afterwards. */
export async function changePassword(input: ChangePasswordRequest): Promise<void> {
  await platformFetch<void>(`${CURRENT}/password`, { method: 'POST', body: JSON.stringify(input) })
}

export async function listMyOrganisations(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<OrganisationMembership>> {
  const list = await platformFetch<CurrentUserOrganisationList>(`${CURRENT}/organisations?${pageQuery(page, pageSize)}`)
  return { ...list, items: list.items.map(mapOrganisationMembership) }
}

/** Every organisation the account belongs to, for the switcher. */
export function listAllMyOrganisations(): Promise<OrganisationMembership[]> {
  return fetchAllPages(listMyOrganisations)
}

/** The grants an API token may be given, as offered by the platform. */
export async function listAPITokenGrants(): Promise<APITokenGrants> {
  return platformFetch<APITokenGrants>('/api/v1/api-token-grants')
}

function tokensPath(orgId: string): string {
  return `${CURRENT}/organisations/${seg(orgId)}/api-tokens`
}

export async function listAPITokens(orgId: string, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<APIToken>> {
  return platformFetch<Page<APIToken>>(`${tokensPath(orgId)}?${pageQuery(page, pageSize)}`)
}

/** The answer carries the token's secret, shown once and never again. */
export async function createAPIToken(orgId: string, input: CreateAPITokenRequest): Promise<CreatedAPIToken> {
  return platformFetch<CreatedAPIToken>(tokensPath(orgId), { method: 'POST', body: JSON.stringify(input) })
}

export async function revokeAPIToken(orgId: string, tokenId: string): Promise<void> {
  await platformFetch<void>(`${tokensPath(orgId)}/${seg(tokenId)}`, { method: 'DELETE' })
}
