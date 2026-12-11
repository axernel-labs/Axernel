import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import type { AgentVersion } from '@/api/agents'
import { previewAgents } from '@/preview/handlers/agents'
import { previewEnvironments } from '@/preview/handlers/environments'
import { AgentDetail } from './agent-detail'
import { SheetHost } from '@/test-support/sheet-host'

const [AGENT] = previewAgents()
const [ENVIRONMENT] = previewEnvironments()

const OLDER: AgentVersion = {
  ...AGENT.currentVersion,
  id: 'older-version',
  version: 1,
  spec: { ...AGENT.currentVersion.spec, instructions: 'List the merged pull requests.' },
}
const CURRENT: AgentVersion = {
  ...AGENT.currentVersion,
  version: 2,
  spec: {
    ...AGENT.currentVersion.spec,
    inputSchema: { type: 'object', properties: { since: { type: 'string' } } },
    skillBundles: [{ name: 'changelog', version: 3 }],
    mcpConnections: [{ connectionName: 'github', allowedTools: ['search_pull_requests', 'get_pull_request'] }],
    environmentSecrets: [{ variable: 'GITHUB_TOKEN', secretId: 'secret-1', version: 2, key: 'token' }],
    artifacts: [{ name: 'notes', fileName: 'release-notes.md', required: true, mediaType: 'text/markdown' }],
  },
}
const WITH_HISTORY = { ...AGENT, currentVersion: CURRENT }

const meta = {
  title: 'Features/Agents/AgentDetail',
  component: AgentDetail,
  tags: ['ai-generated'],
  decorators: [
    (Story) => (
      <SheetHost>
        <Story />
      </SheetHost>
    ),
  ],
  args: {
    agent: WITH_HISTORY,
    shown: CURRENT,
    versions: [OLDER, CURRENT],
    modelName: 'Claude Sonnet',
    environment: { environment: ENVIRONMENT, version: ENVIRONMENT.currentVersion },
    secretNames: { 'secret-1': 'github' },
    onShowCurrent: () => {},
  },
} satisfies Meta<typeof AgentDetail>

export default meta
type Story = StoryObj<typeof meta>

/** Every reference the spec can carry, each in its own panel beside the text. */
export const Current: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByText('github, key token')).toBeVisible()
    await expect(canvas.queryByRole('status')).not.toBeInTheDocument()
  },
}

/** An older version says it is not the one sessions start on. */
export const OlderVersion: Story = {
  args: { shown: OLDER },
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('status')).toHaveTextContent('You are reading version 1. Version 2 is current')
    await expect(canvas.getByText('List the merged pull requests.')).toBeVisible()
  },
}
