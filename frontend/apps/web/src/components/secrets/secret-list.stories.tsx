import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, userEvent } from 'storybook/test'
import { previewSecrets } from '@/preview/handlers/secrets'
import { SecretList } from './secret-list'

const SECRETS = previewSecrets()
const [GITHUB] = SECRETS

const meta = {
  title: 'Features/Secrets/SecretList',
  component: SecretList,
  tags: ['ai-generated'],
  args: { status: 'ready', secrets: SECRETS, onOpen: fn(), onEdit: fn(), onDelete: fn(), onCreate: fn(), onReload: fn() },
} satisfies Meta<typeof SecretList>

export default meta
type Story = StoryObj<typeof meta>

/** Key names are listed and no value ever is; Delete acts on the row, not on what the row opens. */
export const Populated: Story = {
  play: async ({ canvas, args }) => {
    await expect(canvas.getByText(GITHUB.currentVersion.keys.join(', '))).toBeVisible()
    await userEvent.click(canvas.getByRole('button', { name: 'Delete' }))
    await expect(args.onDelete).toHaveBeenCalledWith(GITHUB)
    await expect(args.onOpen).not.toHaveBeenCalled()
  },
}

export const Loading: Story = { args: { status: 'loading', secrets: [] } }

export const Empty: Story = { args: { secrets: [] } }

export const Error: Story = { args: { status: 'error', secrets: [] } }
