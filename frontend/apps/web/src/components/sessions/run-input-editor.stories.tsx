import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent } from 'storybook/test'
import { useRunInput } from '@/hooks/use-run-input'
import { RunInputEditor } from './run-input-editor'

const RESEARCH = {
  type: 'object',
  required: ['question'],
  properties: { question: { type: 'string', minLength: 1 }, depth: { enum: ['brief', 'detailed'] }, writeNotes: { type: 'boolean' }, maxSources: { type: 'integer', maximum: 5 } },
}

function Editor({ schema, carried }: { schema: unknown; carried?: unknown }) {
  const input = useRunInput(schema, carried)
  return (
    <div className="flex max-w-[640px] flex-col gap-3">
      <RunInputEditor input={input} disabled={false} />
      <button type="button" className="w-fit text-meta underline" onClick={() => input.attempt()}>
        Check
      </button>
    </div>
  )
}

const meta = {
  title: 'Features/Sessions/RunInputEditor',
  component: Editor,
  args: { schema: RESEARCH },
} satisfies Meta<typeof Editor>

export default meta
type Story = StoryObj<typeof meta>

/** A flat schema reads as a form. A Send names each problem under its field. */
export const Fields: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('button', { name: 'Check' }))
    await expect(canvas.getByText('Question is required')).toBeVisible()
  },
}

/** What was typed carries into the JSON view. */
export const SwitchToJson: Story = {
  args: { carried: { question: 'What is the capital of Australia?', writeNotes: true } },
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('radio', { name: 'JSON' }))
    await expect(canvas.getByLabelText('Input JSON')).toHaveValue('{\n  "question": "What is the capital of Australia?",\n  "writeNotes": true\n}')
  },
}

/** A schema a form cannot say is written as JSON only. */
export const JsonOnly: Story = { args: { schema: { type: 'object', properties: { items: { type: 'array', items: { type: 'string' } } } } } }
