import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { withRefusals } from './refusals'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { organisationPath, projectPath, seg } from './scope'

export type MCPConnection = components['schemas']['MCPConnection']
export type CreateMCPConnectionRequest = components['schemas']['CreateMCPConnectionRequest']
export type MCPTool = components['schemas']['MCPTool']
export type DiscoverMCPToolsRequest = components['schemas']['DiscoverMCPToolsRequest']
type MCPToolList = components['schemas']['MCPToolList']

function connectionsPath(): string {
  return `${organisationPath()}/mcp-connections`
}

export async function listMCPConnections(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<MCPConnection>> {
  return platformFetch<Page<MCPConnection>>(`${connectionsPath()}?${pageQuery(page, pageSize)}`)
}

export function listAllMCPConnections(): Promise<MCPConnection[]> {
  return fetchAllPages(listMCPConnections)
}

export async function createMCPConnection(input: CreateMCPConnectionRequest): Promise<MCPConnection> {
  return withRefusals(
    platformFetch<MCPConnection>(connectionsPath(), { method: 'POST', body: JSON.stringify(input) }),
    { [APIErrorCode.already_exists]: `An MCP connection named ${input.name} already exists in this organisation. Pick another name.` },
  )
}

export async function getMCPConnection(connectionId: string): Promise<MCPConnection> {
  return platformFetch<MCPConnection>(`${connectionsPath()}/${seg(connectionId)}`)
}

/** Lists the connection's tools, from the current project, with a stored
 *  authorization or transient headers (never both). */
export async function discoverMCPTools(connectionId: string, input: DiscoverMCPToolsRequest = {}): Promise<MCPTool[]> {
  const list = await platformFetch<MCPToolList>(`${projectPath()}/mcp-connections/${seg(connectionId)}/discover-tools`, {
    method: 'POST',
    body: JSON.stringify(input),
  })
  return list.items
}
