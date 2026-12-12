import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, userEvent } from 'storybook/test'
import { ComputeProviderOwner, ComputeProviderType } from '@/api/contract'
import { previewComputeProviders } from '@/preview/handlers/compute-providers'
import { ComputeProviderList } from './compute-provider-list'

const [DOCKER, PLATFORM] = previewComputeProviders()
const MODAL = {
  ...DOCKER, id: 'modal-provider', name: 'modal-production', type: ComputeProviderType.modal, maxLifetimeMinutes: 1440, idleTimeoutMinutes: 10,
  configuration: { modal: { appName: 'axernel-sandboxes', environment: 'main' } },
}

const meta = {
  title: 'Features/ComputeProviders/ComputeProviderList',
  component: ComputeProviderList,
  tags: ['ai-generated'],
  args: { status: 'ready', providers: [MODAL, DOCKER], onOpen: fn(), onCreate: fn(), onReload: fn() },
} satisfies Meta<typeof ComputeProviderList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {}

/** The built-in provider a fresh installation seeds reads as the platform's, and
 *  opening it inspects it: nothing about it is this organisation's to change. */
export const WithPlatformProvider: Story = {
  args: { providers: [MODAL, DOCKER, PLATFORM] },
  play: async ({ canvas, args }) => {
    await expect(canvas.getAllByText('Organisation')).toHaveLength(2)
    await expect(canvas.getByText('Platform')).toBeVisible()
    await expect(PLATFORM.owner).toBe(ComputeProviderOwner.COMPUTE_PROVIDER_OWNER_PLATFORM)
    await userEvent.click(canvas.getByRole('link', { name: PLATFORM.name }))
    await expect(args.onOpen).toHaveBeenCalledWith(PLATFORM)
  },
}

export const Empty: Story = { args: { providers: [] } }
