import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, userEvent, within } from 'storybook/test'
import { previewMCPAuthorizations } from '@/preview/handlers/mcp'
import { ReplyComposer } from './reply-composer'

const meta = {
  title: 'Features/Sessions/ReplyComposer',
  component: ReplyComposer,
  args: {
    mcpConnections: [],
    mcpDefaults: [],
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

const [authorization] = previewMCPAuthorizations()
const mcpConnections = [{ connectionName: 'linear', allowedTools: ['*'] }]
const answers = [{ questionId: 'q1', value: 'New Zealand' }, { questionId: 'q2', value: 'No' }]

export const SessionDefault: Story = {
  args: {
    mcpConnections,
    mcpDefaults: [{ connectionId: authorization.connectionId, authorizationId: authorization.id }],
    submit: fn(),
  },
  play: async ({ canvas, args }) => {
    await canvas.findByText(`${authorization.name} (session default)`)
    await userEvent.type(canvas.getByLabelText(/Which country/), ' New Zealand ')
    await userEvent.type(canvas.getByLabelText(/history/), 'No')
    await userEvent.click(canvas.getByRole('button', { name: 'Send answers' }))
    await expect(args.submit).toHaveBeenCalledWith({ answers })
  },
}

export const RequiredAuthorization: Story = {
  args: { mcpConnections, submit: fn() },
  play: async ({ canvas, args }) => {
    await userEvent.type(canvas.getByLabelText(/Which country/), 'New Zealand')
    await userEvent.type(canvas.getByLabelText(/history/), 'No')
    const picker = await canvas.findByRole('combobox', { name: 'linear' })
    await expect(canvas.getByRole('button', { name: 'Send answers' })).toBeDisabled()
    await userEvent.click(picker)
    await within(document.body).findByRole('option', { name: authorization.name })
    await userEvent.keyboard('release{Enter}')
    const send = await canvas.findByRole('button', { name: 'Send answers' })
    await expect(send).toBeEnabled()
    await userEvent.click(send)
    await expect(args.submit).toHaveBeenCalledWith({
      answers, mcpCredentials: [{ connectionName: 'linear', authorizationId: authorization.id }],
    })
  },
}

/** Every question needs an answer before anything is sent. */
export const Unanswered: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('button', { name: 'Send answers' }))
    await expect(canvas.getAllByText('Enter an answer')).toHaveLength(2)
  },
}

export const Refused: Story = {
  args: {
    mcpConnections,
    mcpDefaults: [{ connectionId: authorization.connectionId }],
    submit: async () => {
      throw new Error('The session is no longer waiting for these answers.')
    },
  },
  play: async ({ canvas }) => {
    await userEvent.type(canvas.getByLabelText(/Which country/), 'New Zealand')
    await userEvent.type(canvas.getByLabelText(/history/), 'No')
    await userEvent.click(await canvas.findByRole('combobox', { name: 'linear' }))
    await within(document.body).findByRole('option', { name: authorization.name })
    await userEvent.keyboard('release{Enter}')
    await userEvent.click(await canvas.findByRole('button', { name: 'Send answers' }))
    await expect(await canvas.findByText('The session is no longer waiting for these answers.')).toBeVisible()
    await expect(canvas.getByLabelText(/Which country/)).toHaveValue('New Zealand')
    await expect(canvas.getByRole('combobox', { name: 'linear' })).toHaveTextContent(authorization.name)
  },
}
