import type { Meta, StoryObj } from '@storybook/react-vite'
import { fn } from 'storybook/test'
import { ComputeProviderType } from '@/api/contract'
import { previewComputeProviders } from '@/preview/handlers/compute-providers'
import { ComputeProviderList } from './compute-provider-list'

const [DOCKER] = previewComputeProviders()
const MODAL = {
  ...DOCKER, id: 'modal-provider', name: 'modal-production', type: ComputeProviderType.modal, maxLifetimeMinutes: 1440, idleTimeoutMinutes: 10,
  configuration: { modal: { appName: 'axernel-sandboxes', environment: 'main' } },
}

const meta = {
  title: 'Features/ComputeProviders/ComputeProviderList',
  component: ComputeProviderList,
  tags: ['ai-generated'],
  args: { status: 'ready', providers: [MODAL, DOCKER], onOpen: fn(), onForget: fn(), onCreate: fn(), onReload: fn() },
} satisfies Meta<typeof ComputeProviderList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {}

/** The platform cannot list compute providers, so the empty state says what this page shows instead. */
export const Empty: Story = { args: { providers: [] } }
