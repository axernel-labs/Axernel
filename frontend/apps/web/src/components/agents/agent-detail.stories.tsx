import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import type { AgentVersion } from '@/api/agents'
import { ProjectGate } from '@/components/project-gate'
import { previewAgents } from '@/preview/handlers/agents'
import { previewEnvironments } from '@/preview/handlers/environments'
import { AgentDetail } from './agent-detail'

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
const DYNAMIC: AgentVersion = {
  ...CURRENT,
  spec: {
    ...CURRENT.spec,
    artifacts: [],
    dynamicArtifacts: { minFiles: 1, maxFiles: 5 },
  },
}
const WITH_HISTORY = { ...AGENT, currentVersion: CURRENT }

const meta = {
  title: 'Features/Agents/AgentDetail',
  component: AgentDetail,
  tags: ['ai-generated'],
  decorators: [
    (Story) => (
      <ProjectGate>
        <Story />
      </ProjectGate>
    ),
  ],
  args: {
    agent: WITH_HISTORY,
    shown: CURRENT,
    versions: [OLDER, CURRENT],
    modelName: 'Claude Sonnet',
    environment: { environment: ENVIRONMENT, version: ENVIRONMENT.currentVersion },
    secretNames: { 'secret-1': 'github' },
  },
} satisfies Meta<typeof AgentDetail>

export default meta
type Story = StoryObj<typeof meta>

/** Every reference the spec can carry, each in its own panel beside the text. */
export const Setup: Story = {
  parameters: { router: { initialEntries: ['/?tab=setup'] } },
  play: async ({ canvas }) => {
    await expect(await canvas.findByText('github, key token')).toBeVisible()
    await expect(canvas.queryByRole('status')).not.toBeInTheDocument()
  },
}

export const DynamicArtifacts: Story = {
  parameters: { router: { initialEntries: ['/?tab=setup'] } },
  args: {
    agent: { ...AGENT, currentVersion: DYNAMIC },
    shown: DYNAMIC,
    versions: [OLDER, DYNAMIC],
  },
  play: async ({ canvas }) => {
    await expect(await canvas.findByText('Dynamic')).toBeVisible()
    await expect(canvas.getByText('Minimum files').nextElementSibling).toHaveTextContent('1')
    await expect(canvas.getByText('Maximum files').nextElementSibling).toHaveTextContent('5')
  },
}

export const AgentChoosesFiles: Story = {
  parameters: {
    router: { initialEntries: ['/?tab=setup&version=older-version'] },
  },
  args: {
    shown: {
      ...OLDER,
      spec: { ...OLDER.spec, artifacts: [], dynamicArtifacts: {} },
    },
  },
  play: async ({ canvas }) => {
    await expect(await canvas.findByText('Agent decides')).toBeVisible()
    await expect(canvas.getByText('Minimum files').nextElementSibling).toHaveTextContent('0')
    await expect(canvas.queryByText('release-notes.md')).not.toBeInTheDocument()
  },
}

/** An older version says it is not the one sessions start on. */
export const OlderVersion: Story = {
  parameters: { router: { initialEntries: ['/?version=older-version'] } },
  args: { shown: OLDER },
  play: async ({ canvas }) => {
    await expect(await canvas.findByRole('status')).toHaveTextContent('Viewing version 1. New sessions use version 2 by default.')
    await expect(canvas.getByText('List the merged pull requests.')).toBeVisible()
  },
}

/** The code and the file come from the agent itself. */
export const UseInCode: Story = {
  parameters: { router: { initialEntries: ['/?tab=code&language=yaml'] } },
  play: async ({ canvas }) => {
    await expect(await canvas.findByRole('region', { name: 'Agent file' })).toHaveTextContent('connectionName: github')
  },
}
