import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { withRefusals, type Refusals } from './refusals'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { organisationPath, seg } from './scope'

export type Organisation = components['schemas']['Organisation']
export type OrganisationMember = components['schemas']['OrganisationMember']
export type AddOrganisationMemberRequest = components['schemas']['AddOrganisationMemberRequest']
type ChangeOrganisationMemberRoleRequest = components['schemas']['ChangeOrganisationMemberRoleRequest']

const ADD_REFUSALS: Refusals = {
  [APIErrorCode.not_found]: 'No account uses this email. They need to sign up first, then you can add them.',
  [APIErrorCode.already_exists]: 'This account is already a member of the organisation.',
}

const LAST_ADMIN_REFUSALS: Refusals = {
  [APIErrorCode.last_organisation_admin]: 'The organisation needs at least one admin. Make another member an admin first.',
}

export function listAllOrganisationMembers(): Promise<OrganisationMember[]> {
  return fetchAllPages(listOrganisationMembers)
}

export async function listOrganisationMembers(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<OrganisationMember>> {
  return platformFetch<Page<OrganisationMember>>(`${organisationPath()}/members?${pageQuery(page, pageSize)}`)
}

/** Adds an existing account by email. */
export async function addOrganisationMember(input: AddOrganisationMemberRequest): Promise<OrganisationMember> {
  return withRefusals(platformFetch<OrganisationMember>(`${organisationPath()}/members`, { method: 'POST', body: JSON.stringify(input) }), ADD_REFUSALS)
}

/** Refused with `last_organisation_admin` when it would leave no admin. */
export async function changeOrganisationMemberRole(userId: string, input: ChangeOrganisationMemberRoleRequest): Promise<OrganisationMember> {
  return withRefusals(platformFetch<OrganisationMember>(`${organisationPath()}/members/${seg(userId)}`, { method: 'PUT', body: JSON.stringify(input) }), LAST_ADMIN_REFUSALS)
}

export async function removeOrganisationMember(userId: string): Promise<void> {
  await withRefusals(platformFetch<void>(`${organisationPath()}/members/${seg(userId)}`, { method: 'DELETE' }), LAST_ADMIN_REFUSALS)
}
