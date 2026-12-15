import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { withRefusals, type Refusals } from './refusals'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { projectPath, seg } from './scope'

export type MCPAuthorization = components['schemas']['MCPAuthorization']
export type CreateMCPAuthorizationRequest = components['schemas']['CreateMCPAuthorizationRequest']
export type MCPAuthorizationConnectResponse = components['schemas']['MCPAuthorizationConnectResponse']

export const MCP_CREDENTIAL_REFUSALS: Refusals = {
  [APIErrorCode.mcp_authorization_deleting]: 'An MCP authorization is being deleted. Choose another authorization to continue.',
}

// Authorizations belong to the current project; each is for one connection
// of the organisation.
function authorizationPath(authorizationId: string): string {
  return `${projectPath()}/mcp-authorizations/${seg(authorizationId)}`
}

function connectionAuthorizationsPath(connectionId: string): string {
  return `${projectPath()}/mcp-connections/${seg(connectionId)}/authorizations`
}

export async function listMCPAuthorizations(connectionId: string, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<MCPAuthorization>> {
  return platformFetch<Page<MCPAuthorization>>(`${connectionAuthorizationsPath(connectionId)}?${pageQuery(page, pageSize)}`)
}

export function listAllMCPAuthorizations(connectionId: string): Promise<MCPAuthorization[]> {
  return fetchAllPages((page, pageSize) => listMCPAuthorizations(connectionId, page, pageSize))
}

/** Headers for a header-authenticated connection; none for OAuth, which is
 *  then connected with `connectMCPAuthorization`. */
export async function createMCPAuthorization(connectionId: string, input: CreateMCPAuthorizationRequest): Promise<MCPAuthorization> {
  return withRefusals(
    platformFetch<MCPAuthorization>(connectionAuthorizationsPath(connectionId), { method: 'POST', body: JSON.stringify(input) }),
    { [APIErrorCode.already_exists]: `An authorization named ${input.name} already exists for this connection in this project. Pick another name.` },
  )
}

/** Replaces every stored header and verifies them; a failed check keeps the
 *  new headers with the Ready condition False. */
export async function replaceMCPAuthorizationHeaders(authorizationId: string, headers: Record<string, string>): Promise<MCPAuthorization> {
  return platformFetch<MCPAuthorization>(authorizationPath(authorizationId), { method: 'PUT', body: JSON.stringify({ headers }) })
}

/** Deleting one already gone is a no-op. A 202 means cleanup continues in the
 *  background; deleting again carries it on. */
export async function deleteMCPAuthorization(authorizationId: string): Promise<void> {
  await platformFetch<void>(authorizationPath(authorizationId), { method: 'DELETE' })
}

/** Starts OAuth consent: send the browser to `authorizationUrl` before
 *  `expiresAt`. */
export async function connectMCPAuthorization(authorizationId: string): Promise<MCPAuthorizationConnectResponse> {
  return platformFetch<MCPAuthorizationConnectResponse>(`${authorizationPath(authorizationId)}/connect`, { method: 'POST' })
}

/** Runs tool discovery with the stored credentials and records the result. */
export async function verifyMCPAuthorization(authorizationId: string): Promise<MCPAuthorization> {
  return platformFetch<MCPAuthorization>(`${authorizationPath(authorizationId)}/verify`, { method: 'POST' })
}
