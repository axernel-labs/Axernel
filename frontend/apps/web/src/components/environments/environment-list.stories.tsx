import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { EnvironmentOwner } from '@/api/contract'
import type { Environment } from '@/api/environments'
import { previewAgents } from '@/preview/handlers/agents'
import { previewEnvironments } from '@/preview/handlers/environments'
import { EnvironmentList } from './environment-list'

const [PLATFORM] = previewEnvironments()
const PROJECT: Environment = {
  ...PLATFORM,
  id: 'project-environment',
  owner: EnvironmentOwner.ENVIRONMENT_OWNER_PROJECT,
  name: 'python-data',
  description: 'Python with pandas.',
  currentVersion: { ...PLATFORM.currentVersion, id: 'project-environment-3', version: 3, spec: { image: 'ghcr.io/acme/python-data:2026.12', resources: { cpu: 2, memoryMiB: 4096 } } },
}

const meta = {
  title: 'Features/Environments/EnvironmentList',
  component: EnvironmentList,
  tags: ['ai-generated'],
  args: { status: 'ready', environments: [PLATFORM, PROJECT], agentsUsing: { [PLATFORM.id]: [], [PROJECT.id]: previewAgents() }, onReload: () => {} },
} satisfies Meta<typeof EnvironmentList>

export default meta
type Story = StoryObj<typeof meta>

/** A built-in environment and the project's own, with what runs in each. */
export const Populated: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByText('1 agent')).toBeVisible()
    await expect(canvas.getByText('2 CPU, 4 GiB')).toBeVisible()
    await expect(canvas.getByRole('link', { name: 'python-data' })).toBeVisible()
    await expect(canvas.getByRole('link', { name: 'Edit python-data' })).toBeVisible()
  },
}

export const Loading: Story = { args: { status: 'loading' } }

export const Empty: Story = { args: { environments: [] } }

export const Failed: Story = { args: { status: 'error' } }
