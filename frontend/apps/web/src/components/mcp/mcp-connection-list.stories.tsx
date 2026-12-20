import type { Meta, StoryObj } from '@storybook/react-vite'
import { connectionStanding } from '@/calc/mcp-authorizations'
import { previewAgents } from '@/preview/handlers/agents'
import { MCPAuthenticationType } from '@/api/contract'
import { previewMCPConnections } from '@/preview/handlers/mcp'
import { MCPConnectionList } from './mcp-connection-list'

const [LINEAR] = previewMCPConnections()
const DEEPWIKI = { ...LINEAR, id: 'deepwiki', name: 'deepwiki', description: 'Public documentation for GitHub repositories', endpointUrl: 'https://mcp.deepwiki.com/mcp', authentication: { type: MCPAuthenticationType.none } }

const meta = {
  title: 'Features/MCP/MCPConnectionList',
  component: MCPConnectionList,
  tags: ['ai-generated'],
  args: {
    connections: [LINEAR, DEEPWIKI],
    standings: new Map([LINEAR, DEEPWIKI].map(({ id, authentication }) => [id, connectionStanding(authentication.type, [])])),
    agents: previewAgents(),
  },
} satisfies Meta<typeof MCPConnectionList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {}
