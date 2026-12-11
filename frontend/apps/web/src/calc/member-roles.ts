import { OrganisationRole, ProjectRole } from '@/api/contract'

export const ORGANISATION_ROLE_LABELS: Record<OrganisationRole, string> = {
  [OrganisationRole.ORGANISATION_ROLE_ADMIN]: 'Admin',
  [OrganisationRole.ORGANISATION_ROLE_MEMBER]: 'Member',
}

export const PROJECT_ROLE_LABELS: Record<ProjectRole, string> = {
  [ProjectRole.PROJECT_ROLE_VIEWER]: 'Viewer',
  [ProjectRole.PROJECT_ROLE_AGENT_RUNNER]: 'Agent runner',
  [ProjectRole.PROJECT_ROLE_EDITOR]: 'Editor',
  [ProjectRole.PROJECT_ROLE_ADMIN]: 'Admin',
}

/** What each role may do, said beside the picker. */
export const PROJECT_ROLE_HINTS: Record<ProjectRole, string> = {
  [ProjectRole.PROJECT_ROLE_VIEWER]: 'Reads agents, sessions and run activity',
  [ProjectRole.PROJECT_ROLE_AGENT_RUNNER]: 'Also starts and cancels runs',
  [ProjectRole.PROJECT_ROLE_EDITOR]: 'Also edits the project\'s agents and resources',
  [ProjectRole.PROJECT_ROLE_ADMIN]: 'Also manages members and reads raw audit',
}

export const ORGANISATION_ROLE_HINTS: Record<OrganisationRole, string> = {
  [OrganisationRole.ORGANISATION_ROLE_ADMIN]: 'Manages members, projects and providers',
  [OrganisationRole.ORGANISATION_ROLE_MEMBER]: 'Sees every project; works where given a project role',
}

export type RoleOption<R extends string> = { value: R; label: string; hint: string }

/** A role picker's options, in the enum's own order. */
export function roleOptions<R extends string>(labels: Record<R, string>, hints: Record<R, string>): RoleOption<R>[] {
  return (Object.keys(labels) as R[]).map((value) => ({ value, label: labels[value], hint: hints[value] }))
}
