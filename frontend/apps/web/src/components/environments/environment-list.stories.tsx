import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { EnvironmentOwner } from '@/api/contract'
import type { Environment } from '@/api/environments'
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
  args: { status: 'ready', environments: [PLATFORM, PROJECT], onRowClick: () => {}, onReload: () => {} },
} satisfies Meta<typeof EnvironmentList>

export default meta
type Story = StoryObj<typeof meta>

/** Platform and project environments side by side, the owner its own column. */
export const Populated: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByText('Platform')).toBeVisible()
    await expect(canvas.getByText('2 CPU, 4 GiB')).toBeVisible()
  },
}

export const Loading: Story = { args: { status: 'loading' } }

export const Empty: Story = { args: { environments: [] } }

export const Failed: Story = { args: { status: 'error' } }
