import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, userEvent } from 'storybook/test'
import { ModelProviderConditionStatus } from '@/api/contract'
import { previewModelProviders } from '@/preview/handlers/model-providers'
import { ModelProviderList } from './model-provider-list'

const PROVIDERS = previewModelProviders()
const [PLATFORM, OWN] = PROVIDERS

const meta = {
  title: 'Features/ModelProviders/ModelProviderList',
  component: ModelProviderList,
  tags: ['ai-generated'],
  args: { status: 'ready', providers: PROVIDERS, onEdit: fn(), onRetire: fn(), onCreate: fn(), onReload: fn() },
} satisfies Meta<typeof ModelProviderList>

export default meta
type Story = StoryObj<typeof meta>

/** The organisation's own provider can be changed; the platform's is shared and offers nothing. */
export const Populated: Story = {
  play: async ({ canvas, args }) => {
    await expect(canvas.getAllByRole('button', { name: 'Edit' })).toHaveLength(1)
    await userEvent.click(canvas.getByRole('button', { name: 'Retire' }))
    await expect(args.onRetire).toHaveBeenCalledWith(OWN)
    await expect(canvas.getByText(PLATFORM.name)).toBeVisible()
  },
}

/** A key the gateway refused reads as a failure, with the platform's sentence on hover. */
export const SyncFailed: Story = {
  args: {
    providers: [
      {
        ...OWN,
        status: { conditions: [{ ...OWN.status.conditions![0], status: ModelProviderConditionStatus.False, reason: 'SyncRejected', message: 'The gateway refused the key.' }] },
      },
    ],
  },
}

export const Loading: Story = { args: { status: 'loading', providers: [] } }

export const Empty: Story = { args: { providers: [] } }

export const Error: Story = { args: { status: 'error', providers: [] } }
