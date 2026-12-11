import type { Meta, StoryObj } from '@storybook/react-vite'
import { fn } from 'storybook/test'
import { MCPAuthenticationType } from '@/api/contract'
import { previewMCPConnections } from '@/preview/handlers/mcp'
import { MCPConnectionList } from './mcp-connection-list'

const [LINEAR] = previewMCPConnections()
const DEEPWIKI = { ...LINEAR, id: 'deepwiki', name: 'deepwiki', description: 'Public documentation for GitHub repositories', endpointUrl: 'https://mcp.deepwiki.com/mcp', authentication: { type: MCPAuthenticationType.none } }

const meta = {
  title: 'Features/MCP/MCPConnectionList',
  component: MCPConnectionList,
  tags: ['ai-generated'],
  args: { status: 'ready', connections: [LINEAR, DEEPWIKI], onOpen: fn(), onCreate: fn(), onReload: fn() },
} satisfies Meta<typeof MCPConnectionList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {}

export const Loading: Story = { args: { status: 'loading', connections: [] } }

export const Empty: Story = { args: { connections: [] } }
