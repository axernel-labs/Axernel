export const ROUTES = {
  signIn: '/sign-in',
  signUp: '/sign-up',
  /** Where GitHub sign-in returns to with the cookies set. */
  authCallback: '/auth/callback',
  cliApprove: '/cli/approve',
  cliAuthCallback: '/auth/callback/cli',
  /** Where the MCP OAuth callback sends the browser, with `result`. */
  mcpConsent: '/mcp-consent',
  /** Where the platform sends a failed GitHub sign-in, with `auth_error`. */
  login: '/login',

  // Project screens: behind `ProjectGate`.
  overview: '/overview',
  sessions: '/sessions',
  newSession: '/sessions/new',
  session: '/sessions/:sessionId',
  agents: '/agents',
  newAgent: '/agents/new',
  agent: '/agents/:agentId',
  editAgent: '/agents/:agentId/edit',
  environments: '/environments',
  newEnvironment: '/environments/new',
  environment: '/environments/:environmentId',
  editEnvironment: '/environments/:environmentId/edit',
  secrets: '/secrets',
  files: '/files',
  usage: '/usage',

  // Organisation screens: need an organisation, not a project.
  projects: '/projects',
  project: '/projects/:projectId',
  projectMembers: '/projects/:projectId/members',
  organisation: '/organisation',
  organisationMembers: '/organisation/members',
  modelProviders: '/model-providers',
  computeProviders: '/compute-providers',
  mcpConnections: '/mcp-connections',
  skillBundles: '/skill-bundles',

  account: '/account',
} as const

export type RoutePath = (typeof ROUTES)[keyof typeof ROUTES]

export function sessionPath(sessionId: string): string {
  return ROUTES.session.replace(':sessionId', encodeURIComponent(sessionId))
}

/** `/sessions/new`, with the agent to preselect when there is one. */
export function newSessionPath(agentId?: string): string {
  return agentId ? `${ROUTES.newSession}?agentId=${encodeURIComponent(agentId)}` : ROUTES.newSession
}

export function agentPath(agentId: string): string {
  return ROUTES.agent.replace(':agentId', encodeURIComponent(agentId))
}

export function editAgentPath(agentId: string): string {
  return ROUTES.editAgent.replace(':agentId', encodeURIComponent(agentId))
}

export function environmentPath(environmentId: string): string {
  return ROUTES.environment.replace(':environmentId', encodeURIComponent(environmentId))
}

export function editEnvironmentPath(environmentId: string): string {
  return ROUTES.editEnvironment.replace(':environmentId', encodeURIComponent(environmentId))
}

export function projectPath(projectId: string): string {
  return ROUTES.project.replace(':projectId', encodeURIComponent(projectId))
}

export function projectMembersPath(projectId: string): string {
  return ROUTES.projectMembers.replace(':projectId', encodeURIComponent(projectId))
}
