import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, userEvent, waitFor } from 'storybook/test'
import { MCPAuthenticationType, MCPAuthorizationConditionStatus } from '@/api/contract'
import { announceConsentGranted } from '@/lib/mcp-consent-events'
import { previewMCPAuthorizations, previewMCPConnections } from '@/preview/handlers/mcp'
import { previewProjects } from '@/preview/handlers/projects'
import { NOW } from '@/preview/respond'
import { MCPAuthorizations } from './mcp-authorizations'

const [LINEAR] = previewMCPConnections()
const [BOT] = previewMCPAuthorizations()
const [PROJECT] = previewProjects()
const AWAITING = {
  ...BOT,
  status: { conditions: [{ type: 'Ready', status: MCPAuthorizationConditionStatus.False, lastTransitionTime: NOW, reason: 'AwaitingConsent', message: 'Waiting for the user to grant access.' }] },
}

const meta = {
  title: 'Features/MCP/MCPAuthorizations',
  component: MCPAuthorizations,
  tags: ['ai-generated'],
  args: {
    connection: { ...LINEAR, authentication: { type: MCPAuthenticationType.oauth } },
    project: PROJECT,
    list: { status: 'ready', items: [AWAITING] },
    reload: fn(),
  },
} satisfies Meta<typeof MCPAuthorizations>

export default meta
type Story = StoryObj<typeof meta>

/** Consent granted in its own tab is checked here without a click. */
export const ConsentGranted: Story = {
  play: async ({ args, canvas }) => {
    await userEvent.click(canvas.getByRole('button', { name: `Sign in ${BOT.name}` }))
    await waitFor(async () => expect(canvas.getByText(`Grant access for ${BOT.name}`)).toBeVisible())
    await waitFor(() => expect(args.reload).toHaveBeenCalledTimes(1))
    announceConsentGranted()
    await waitFor(() => expect(args.reload).toHaveBeenCalledTimes(2))
    await expect(canvas.queryByText(`Grant access for ${BOT.name}`)).toBeNull()
  },
}
