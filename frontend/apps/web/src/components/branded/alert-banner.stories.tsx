import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn } from 'storybook/test'
import { AlertBanner } from './alert-banner'

const meta = {
  title: 'Branded/AlertBanner',
  component: AlertBanner,
  tags: ['ai-generated'],
  args: { children: 'Run failed: could not reach the platform.' },
  decorators: [
    (Story) => (
      <div className="bg-card w-[620px] max-w-full p-4">
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof AlertBanner>

export default meta
type Story = StoryObj<typeof meta>

/** `danger` is the default, so every caller that predates tones is unchanged. */
export const Default: Story = {}

export const WithAction: Story = {
  args: { action: { label: 'Retry', onClick: fn() } },
  play: async ({ canvas, userEvent, args }) => {
    await userEvent.click(canvas.getByRole('button', { name: /retry/i }))
    await expect(args.action!.onClick).toHaveBeenCalled()
  },
}

export const ActionDisabled: Story = {
  args: { action: { label: 'Retry', onClick: fn(), disabled: true } },
}

/** `blocking`: it has not failed yet, but it will unless you deal with this. */
export const Blocking: Story = {
  args: {
    tone: 'blocking',
    children: 'This agent has no output schema. Runs will not validate their answer before it is shown.',
    action: { label: 'Add a schema', onClick: fn() },
  },
}

/** `info`: we changed something about your input, and you should know. */
export const Info: Story = {
  args: {
    tone: 'info',
    children: "The requested idle timeout exceeded the compute provider's limit. Axernel capped it itself.",
    action: { label: 'Dismiss', onClick: fn() },
  },
}

/** All three together: proof that severity reads off the hue alone, and that
 *  the message stays ink in every one of them (§7). */
export const EveryTone: Story = {
  render: () => (
    <div className="flex flex-col gap-3">
      <AlertBanner>Run failed: could not reach the platform.</AlertBanner>
      <AlertBanner tone="blocking">
        This agent has no output schema. Runs will not validate their answer before it is shown.
      </AlertBanner>
      <AlertBanner tone="info">
        The requested idle timeout exceeded the compute provider's limit. Axernel capped it itself.
      </AlertBanner>
    </div>
  ),
}

/** Long copy wraps and the action holds its place on the right. */
export const LongMessageWithAction: Story = {
  args: {
    tone: 'blocking',
    children:
      'This agent has no output schema, and two of its sessions have runs still waiting on an answer. Add a schema before the next run, or its answer will not be validated either.',
    action: { label: 'Add a schema', onClick: fn() },
  },
}
