// Which organisation and project the screens are scoped to. Ids only, never a
// token: the selection is not a secret and may outlive a login, so nothing
// clears it. A stored id the account cannot see falls back to the first one
// it can (the current organisation and project contexts decide that).
//
// Resource modules read the scope here rather than taking ids from every
// page, so a page calls `listAgents()` and the module builds the path.
//
// The scope is held per tab: storage only seeds it at load and remembers the
// last choice for the next tab, so switching project in one tab never moves
// the requests of another.

export const ORGANISATION_CHANGED = 'axernel-organisation-changed'
export const PROJECT_CHANGED = 'axernel-project-changed'

const CURRENT_ORGANISATION_KEY = 'axernel.currentOrganisation'
const CURRENT_PROJECT_KEY = 'axernel.currentProject'

function read(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function remember(key: string, id: string): void {
  try {
    localStorage.setItem(key, id)
  } catch {
    // Storage only seeds new tabs; this tab's scope is already held in memory.
  }
}

let currentOrganisationId = read(CURRENT_ORGANISATION_KEY)
let currentProjectId = read(CURRENT_PROJECT_KEY)

export function getCurrentOrganisationId(): string | null {
  return currentOrganisationId
}

export function setCurrentOrganisationId(id: string): void {
  currentOrganisationId = id
  remember(CURRENT_ORGANISATION_KEY, id)
  window.dispatchEvent(new Event(ORGANISATION_CHANGED))
}

export function getCurrentProjectId(): string | null {
  return currentProjectId
}

export function setCurrentProjectId(id: string): void {
  currentProjectId = id
  remember(CURRENT_PROJECT_KEY, id)
  window.dispatchEvent(new Event(PROJECT_CHANGED))
}

/** `/api/v1/organisations/{orgId}` for the current organisation. Screens that
 *  call it sit behind the organisation gate, so a missing one is a bug. */
export function organisationPath(): string {
  const orgId = getCurrentOrganisationId()
  if (!orgId) throw new Error('No organisation is selected')
  return `/api/v1/organisations/${encodeURIComponent(orgId)}`
}

/** `/api/v1/projects/{projectId}` for the current project, or the one named.
 *  Screens that call it sit behind `ProjectGate`, so a missing one is a bug. */
export function projectPath(projectId = getCurrentProjectId()): string {
  if (!projectId) throw new Error('No project is selected')
  return `/api/v1/projects/${encodeURIComponent(projectId)}`
}

/** One path segment, escaped. */
export function seg(id: string): string {
  return encodeURIComponent(id)
}
