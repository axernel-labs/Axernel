import type { Meta, StoryObj } from '@storybook/react-vite'
import { fn } from 'storybook/test'
import { ComputeProviderType } from '@/api/contract'
import { previewComputeProviders } from '@/preview/handlers/compute-providers'
import { ComputeProviderList } from './compute-provider-list'

const [BUILT_IN, LOCAL] = previewComputeProviders()
const MODAL = {
  ...LOCAL, id: 'modal-provider', name: 'modal-production', type: ComputeProviderType.modal, maxLifetimeMinutes: 1440, idleTimeoutMinutes: 10,
  configuration: { modal: { appName: 'axernel-sandboxes', environment: 'main' } },
}

const meta = {
  title: 'Features/ComputeProviders/ComputeProviderList',
  component: ComputeProviderList,
  tags: ['ai-generated'],
  args: { status: 'ready', providers: [MODAL, LOCAL, BUILT_IN], onOpen: fn(), onCreate: fn(), onReload: fn() },
} satisfies Meta<typeof ComputeProviderList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {}

export const Empty: Story = { args: { providers: [] } }
