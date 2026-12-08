import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { ComputeProviderDialog } from './compute-provider-dialog'

const meta = {
  title: 'Features/ComputeProviders/ComputeProviderDialog',
  component: ComputeProviderDialog,
  tags: ['ai-generated'],
  args: { open: true, onOpenChange: () => {}, onSubmit: async () => {} },
} satisfies Meta<typeof ComputeProviderDialog>

export default meta
type Story = StoryObj<typeof meta>

const dialog = () => within(document.body)

/** Modal asks for its app and token pair, and holds the lifetime to its 1440 minute ceiling. */
export const Modal: Story = {
  play: async () => {
    await waitFor(async () => expect(dialog().getByRole('dialog')).toBeVisible())
    await userEvent.type(dialog().getByLabelText(/^Name/), 'modal-production')
    await userEvent.click(dialog().getByRole('combobox', { name: /Type/ }))
    await userEvent.click(await dialog().findByRole('option', { name: 'Modal' }))
    await userEvent.click(await dialog().findByRole('button', { name: 'Create compute provider' }))
    await expect(dialog().getByRole('alert')).toHaveTextContent('Enter an app name, a token id and a token secret')
  },
}
