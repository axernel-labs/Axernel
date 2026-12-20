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
  home: '/home',
  sessions: '/sessions',
  session: '/sessions/:sessionId',
  /** Pick an agent, give it an input, watch the result. `?agentId=` picks one. */
  runAgent: '/run',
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
  projectSettings: '/project-settings',

  // Organisation screens: need an organisation, not a project.
  organisationSettings: '/organisation-settings',
  mcpConnections: '/mcp-connections',
  mcpConnection: '/mcp-connections/:connectionId',
  skills: '/skills',

  apiTokens: '/api-tokens',
  account: '/account',
} as const

export type RoutePath = (typeof ROUTES)[keyof typeof ROUTES]

export function sessionPath(sessionId: string): string {
  return ROUTES.session.replace(':sessionId', encodeURIComponent(sessionId))
}

export function runAgentPath(agentId: string): string {
  return `${ROUTES.runAgent}?agentId=${encodeURIComponent(agentId)}`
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

export function mcpConnectionPath(connectionId: string): string {
  return ROUTES.mcpConnection.replace(':connectionId', encodeURIComponent(connectionId))
}

/** The tabs of the two settings pages, as their addresses spell them. */
export type ProjectSettingsTab = 'members' | 'general'
export type OrganisationSettingsTab = 'projects' | 'models' | 'compute' | 'members'

export function projectSettingsPath(tab: ProjectSettingsTab): string {
  return `${ROUTES.projectSettings}?tab=${tab}`
}

export function organisationSettingsPath(tab: OrganisationSettingsTab): string {
  return `${ROUTES.organisationSettings}?tab=${tab}`
}
