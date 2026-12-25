import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { EnvironmentOwner } from '@/api/contract'
import type { Environment, EnvironmentVersion } from '@/api/environments'
import { previewAgents } from '@/preview/handlers/agents'
import { previewEnvironments } from '@/preview/handlers/environments'
import { EnvironmentDetail } from './environment-detail'

const [PLATFORM] = previewEnvironments()
const OLDER: EnvironmentVersion = { ...PLATFORM.currentVersion, id: 'older', version: 1 }
const CURRENT: EnvironmentVersion = {
  ...PLATFORM.currentVersion,
  id: 'current',
  version: 2,
  spec: {
    image: 'ghcr.io/acme/python-data:2026.12',
    resources: { cpu: 2, memoryMiB: 4096 },
    variables: { PIP_INDEX_URL: 'https://pypi.example.com/simple' },
    tools: [{ name: 'uv', description: 'Python package manager' }],
  },
}
const PROJECT: Environment = { ...PLATFORM, owner: EnvironmentOwner.ENVIRONMENT_OWNER_PROJECT, name: 'python-data', currentVersion: CURRENT }

const meta = {
  title: 'Features/Environments/EnvironmentDetail',
  component: EnvironmentDetail,
  tags: ['ai-generated'],
  decorators: [
    (Story) => (
      <Story />
    ),
  ],
  args: { environment: PROJECT, shown: CURRENT, versions: [OLDER, CURRENT], agentsUsing: previewAgents(), onShowCurrent: () => {} },
} satisfies Meta<typeof EnvironmentDetail>

export default meta
type Story = StoryObj<typeof meta>

export const ProjectEnvironment: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByText('PIP_INDEX_URL')).toBeVisible()
    await expect(canvas.getByRole('link', { name: previewAgents()[0].name })).toBeVisible()
  },
}

/** An older version says it is not the one new agents pin. */
export const OlderVersion: Story = {
  args: { shown: OLDER },
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('status')).toHaveTextContent('Viewing version 1')
  },
}

/** A platform environment is read-only here; its Edit says why. */
export const PlatformEnvironment: Story = { args: { environment: PLATFORM, shown: PLATFORM.currentVersion, versions: [PLATFORM.currentVersion], agentsUsing: [] } }
