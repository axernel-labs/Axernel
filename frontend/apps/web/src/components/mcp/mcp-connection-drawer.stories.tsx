import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, waitFor, within } from 'storybook/test'
import { previewMCPConnections } from '@/preview/handlers/mcp'
import { MCPConnectionDrawer } from './mcp-connection-drawer'

const [LINEAR] = previewMCPConnections()

const meta = {
  title: 'Features/MCP/MCPConnectionDrawer',
  component: MCPConnectionDrawer,
  tags: ['ai-generated'],
  args: { connectionId: LINEAR.id, onClose: () => {} },
} satisfies Meta<typeof MCPConnectionDrawer>

export default meta
type Story = StoryObj<typeof meta>

/** The connection, then the current project's authorizations for it with their state. */
export const HeaderConnection: Story = {
  play: async () => {
    const drawer = within(document.body)
    await waitFor(async () => expect(drawer.getByText('release bot')).toBeVisible())
    await expect(drawer.getByText('Discovery succeeded')).toBeVisible()
  },
}
