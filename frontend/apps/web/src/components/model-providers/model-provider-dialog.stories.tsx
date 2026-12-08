import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor, within } from 'storybook/test'
import { previewModelProviders } from '@/preview/handlers/model-providers'
import { ModelProviderDialog } from './model-provider-dialog'

const [, OWN] = previewModelProviders()

const meta = {
  title: 'Features/ModelProviders/ModelProviderDialog',
  component: ModelProviderDialog,
  tags: ['ai-generated'],
  args: { open: true, onOpenChange: () => {}, onSubmit: async () => {} },
} satisfies Meta<typeof ModelProviderDialog>

export default meta
type Story = StoryObj<typeof meta>

// The dialog portals to `document.body`, outside the story's own canvas.
const dialog = () => within(document.body)

const settled = () => waitFor(async () => expect(dialog().getByRole('dialog')).toBeVisible())

/** Everything still missing is named at once, not one field per press. */
export const Create: Story = {
  play: async () => {
    await settled()
    await userEvent.click(dialog().getByRole('button', { name: 'Create model provider' }))
    await expect(dialog().getByRole('alert')).toHaveTextContent('Enter a name, a base URL and an API key. Pick an API format')
  },
}

/** The base URL and API format are fixed, so an edit shows them as values; the key starts blank. */
export const Edit: Story = {
  args: { provider: OWN },
  play: async () => {
    await settled()
    await expect(dialog().getByText(OWN.baseUrl)).toBeVisible()
    await expect(dialog().getByText('Leave blank to keep the current key. A new key replaces it.')).toBeVisible()
  },
}
