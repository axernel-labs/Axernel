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
  [ProjectRole.PROJECT_ROLE_ADMIN]: 'Also manages members and views audit records',
}

export const ORGANISATION_ROLE_HINTS: Record<OrganisationRole, string> = {
  [OrganisationRole.ORGANISATION_ROLE_ADMIN]: 'Manages members, projects and providers',
  [OrganisationRole.ORGANISATION_ROLE_MEMBER]: 'Can see all projects and work in those with an assigned role',
}

export type RoleOption<R extends string> = { value: R; label: string; hint: string }

/** A role picker's options, in the enum's own order. */
export function roleOptions<R extends string>(labels: Record<R, string>, hints: Record<R, string>): RoleOption<R>[] {
  return (Object.keys(labels) as R[]).map((value) => ({ value, label: labels[value], hint: hints[value] }))
}

const { PROJECT_ROLE_VIEWER: VIEWER, PROJECT_ROLE_AGENT_RUNNER: RUNNER, PROJECT_ROLE_EDITOR: EDITOR, PROJECT_ROLE_ADMIN: ADMIN } = ProjectRole

/** What the platform's default project roles allow, each named from the least
 *  role that may: every role can do what the ones before it can. */
export const PROJECT_ABILITIES: { ability: string; roles: ProjectRole[] }[] = [
  { ability: 'See agents, sessions and usage', roles: [VIEWER, RUNNER, EDITOR, ADMIN] },
  { ability: 'Start, reply to and cancel runs', roles: [RUNNER, EDITOR, ADMIN] },
  { ability: 'Upload files', roles: [RUNNER, EDITOR, ADMIN] },
  { ability: 'Edit agents and environments', roles: [EDITOR, ADMIN] },
  { ability: 'Add secrets and MCP authorizations', roles: [ADMIN] },
  { ability: 'View tool inputs and outputs in Audit', roles: [ADMIN] },
  { ability: 'Manage members and rename the project', roles: [ADMIN] },
]
