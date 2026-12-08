import type { components, OrganisationRole } from '@/api/contract'

/** An organisation the signed-in account belongs to, with its role there:
 *  what the organisation switcher lists. */
export type OrganisationMembership = { id: string; name: string; role: OrganisationRole }

export function mapOrganisationMembership(item: components['schemas']['CurrentUserOrganisation']): OrganisationMembership {
  return { id: item.organisation.id, name: item.organisation.name, role: item.role }
}
