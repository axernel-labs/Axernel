import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent } from 'storybook/test'
import { ReplyComposer } from './reply-composer'

const meta = {
  title: 'Features/Sessions/ReplyComposer',
  component: ReplyComposer,
  args: {
    questions: [
      { id: 'q1', prompt: 'Which country do you mean?' },
      { id: 'q2', prompt: 'Should the answer include the history?' },
    ],
    submit: async () => {},
  },
} satisfies Meta<typeof ReplyComposer>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

/** Every question needs an answer before anything is sent. */
export const Unanswered: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('button', { name: 'Send answers' }))
    await expect(canvas.getAllByText('Enter an answer')).toHaveLength(2)
  },
}

export const Refused: Story = {
  args: {
    submit: async () => {
      throw new Error('The session is no longer waiting for these answers.')
    },
  },
  play: async ({ canvas }) => {
    await userEvent.type(canvas.getByLabelText(/Which country/), 'New Zealand')
    await userEvent.type(canvas.getByLabelText(/history/), 'No')
    await userEvent.click(canvas.getByRole('button', { name: 'Send answers' }))
    await expect(await canvas.findByText('The session is no longer waiting for these answers.')).toBeVisible()
  },
}
