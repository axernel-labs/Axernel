import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, waitFor, within } from 'storybook/test'
import { previewComputeProviders, previewPlatformComputeProvider } from '@/preview/handlers/compute-providers'
import { ComputeProviderDrawer } from './compute-provider-drawer'

const [OWN] = previewComputeProviders()
const PLATFORM = previewPlatformComputeProvider()

const meta = {
  title: 'Features/ComputeProviders/ComputeProviderDrawer',
  component: ComputeProviderDrawer,
  tags: ['ai-generated'],
  args: { providerId: PLATFORM.id, revision: 0, onClose: fn(), onRename: fn(), onChangeCredentials: fn() },
} satisfies Meta<typeof ComputeProviderDrawer>

export default meta
type Story = StoryObj<typeof meta>

/** The organisation's own provider keeps both of its actions. */
export const OrganisationOwned: Story = {
  args: { providerId: OWN.id },
  play: async () => {
    const drawer = within(document.body)
    await waitFor(async () => expect(drawer.getByText('Local Docker')).toBeVisible())
    await expect(drawer.getByRole('button', { name: 'Rename' })).toBeVisible()
  },
}

/** The platform's built-in provider can be inspected, and offers no way to
 *  change it: renaming and rotating its credentials are not this organisation's. */
export const PlatformOwned: Story = {
  play: async () => {
    const drawer = within(document.body)
    await waitFor(async () => expect(drawer.getByText('docker')).toBeVisible())
    await expect(drawer.getByText('Platform')).toBeVisible()
    await expect(drawer.getByText('unix:///var/run/docker.sock')).toBeVisible()
    await expect(drawer.queryByRole('button', { name: 'Rename' })).not.toBeInTheDocument()
    await expect(drawer.queryByRole('button', { name: 'Change credentials' })).not.toBeInTheDocument()
  },
}
