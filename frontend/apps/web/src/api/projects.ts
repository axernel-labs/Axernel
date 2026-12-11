import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { withRefusals, type Refusals } from './refusals'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { organisationPath, seg } from './scope'

export type Project = components['schemas']['Project']
export type ProjectMember = components['schemas']['ProjectMember']
export type AddProjectMemberRequest = components['schemas']['AddProjectMemberRequest']
type CreateProjectRequest = components['schemas']['CreateProjectRequest']
type UpdateProjectRequest = components['schemas']['UpdateProjectRequest']
type ChangeProjectMemberRoleRequest = components['schemas']['ChangeProjectMemberRoleRequest']

// Project ids are explicit here, not read from the current project: the
// projects screen manages every project of the organisation.
function projectById(projectId: string): string {
  return `/api/v1/projects/${seg(projectId)}`
}

const MEMBER_REFUSALS: Refusals = {
  [APIErrorCode.already_exists]: 'This account already has a role in the project.',
  [APIErrorCode.not_found]: 'No member of the organisation has that email. An organisation admin can add them to the organisation first.',
}

export function listAllProjectMembers(projectId: string): Promise<ProjectMember[]> {
  return fetchAllPages((page, pageSize) => listProjectMembers(projectId, page, pageSize))
}

/** Projects for the current organisation, or the one named. */
export async function listProjects(page = 1, pageSize = MAX_PAGE_SIZE, orgId?: string): Promise<Page<Project>> {
  return platformFetch<Page<Project>>(`${organisationPath(orgId)}/projects?${pageQuery(page, pageSize)}`)
}

export function listAllProjects(orgId?: string): Promise<Project[]> {
  return fetchAllPages((page, pageSize) => listProjects(page, pageSize, orgId))
}

export async function createProject(input: CreateProjectRequest): Promise<Project> {
  return platformFetch<Project>(`${organisationPath()}/projects`, { method: 'POST', body: JSON.stringify(input) })
}

export async function getProject(projectId: string): Promise<Project> {
  return platformFetch<Project>(projectById(projectId))
}

export async function updateProject(projectId: string, input: UpdateProjectRequest): Promise<Project> {
  return platformFetch<Project>(projectById(projectId), { method: 'PUT', body: JSON.stringify(input) })
}

export async function listProjectMembers(projectId: string, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<ProjectMember>> {
  return platformFetch<Page<ProjectMember>>(`${projectById(projectId)}/members?${pageQuery(page, pageSize)}`)
}

/** The account must already be a member of the organisation. */
export async function addProjectMember(projectId: string, input: AddProjectMemberRequest): Promise<ProjectMember> {
  return withRefusals(platformFetch<ProjectMember>(`${projectById(projectId)}/members`, { method: 'POST', body: JSON.stringify(input) }), MEMBER_REFUSALS)
}

export async function changeProjectMemberRole(projectId: string, userId: string, input: ChangeProjectMemberRoleRequest): Promise<ProjectMember> {
  return platformFetch<ProjectMember>(`${projectById(projectId)}/members/${seg(userId)}`, { method: 'PUT', body: JSON.stringify(input) })
}

export async function removeProjectMember(projectId: string, userId: string): Promise<void> {
  await platformFetch<void>(`${projectById(projectId)}/members/${seg(userId)}`, { method: 'DELETE' })
}
