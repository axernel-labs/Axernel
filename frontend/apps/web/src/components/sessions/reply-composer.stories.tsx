import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, fn, userEvent, within } from 'storybook/test'
import { previewProjectFiles } from '@/preview/handlers/files'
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
    files: previewProjectFiles(),
    onUploadFile: async () => previewProjectFiles()[0],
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
    await expect(args.submit).toHaveBeenCalledWith({ answers, attachments: [] })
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
      answers, attachments: [], mcpCredentials: [{ connectionName: 'linear', authorizationId: authorization.id }],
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

const LONG_PROMPT = 'Please attach or provide the service metrics CSV for this run. No data file was attached: /workspace, /workspace/artifacts/867c59f8-9fe1-4b5c-abd6-e20e4443df2a, /mnt, /opt, /srv, /home and /tmp are empty, and a full search for CSV files returned nothing.'

/** A question can be a paragraph and its answer longer still: the question is
 *  read whole, the answer scrolls in its box, and a file can go with it. */
export const LongTextAndAFile: Story = {
  args: { questions: [{ id: 'q1', prompt: LONG_PROMPT }], submit: fn() },
  play: async ({ canvas, args }) => {
    const question = canvas.getByText(LONG_PROMPT)
    await expect(question.scrollWidth).toBeLessThanOrEqual(question.clientWidth)
    const answer = canvas.getByLabelText(LONG_PROMPT)
    await userEvent.click(answer)
    await userEvent.paste('2026-12-03,api,us,10000,810\n'.repeat(200))
    await expect(answer.clientHeight).toBeLessThanOrEqual(320)
    await userEvent.upload(document.querySelector<HTMLInputElement>('input[type=file]')!, new File(['a'], 'metrics.csv'))
    await canvas.findByRole('button', { name: 'Remove' })
    await userEvent.click(canvas.getByRole('button', { name: 'Send answers' }))
    await expect(args.submit).toHaveBeenCalledWith(expect.objectContaining({ attachments: [{ fileId: previewProjectFiles()[0].id, description: '' }] }))
  },
}
