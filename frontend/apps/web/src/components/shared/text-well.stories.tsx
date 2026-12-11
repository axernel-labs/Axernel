import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { TextWell } from './text-well'

const meta = {
  title: 'Shared/TextWell',
  component: TextWell,
  tags: ['ai-generated'],
  args: { label: 'Instructions', text: 'Summarize the ticket in two sentences.' },
} satisfies Meta<typeof TextWell>

export default meta
type Story = StoryObj<typeof meta>

/** Short prose: no highlighting, and nothing to expand. */
export const Prose: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByText(/Summarize the ticket/)).toBeVisible()
    await expect(canvas.getByRole('button', { name: 'Copy Instructions' })).toBeVisible()
    await expect(canvas.queryByRole('button', { name: 'Expand Instructions' })).not.toBeInTheDocument()
  },
}

/** `json`: the same token coloring `JsonEditor` uses (`components/ui/json-highlight`),
 *  read-only, no textarea underneath it. */
export const Json: Story = {
  args: { label: 'Input schema', text: '{\n  "type": "object",\n  "required": true\n}', json: true },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    await expect(canvas.getByText('"type":')).toHaveClass('font-medium')
    await expect(canvas.getByText('true')).toHaveClass('italic')
  },
}

/** Past sixteen lines the well scrolls and offers to expand, which opens the
 *  same text in the dialog the rest of the app expands into. */
export const Overflowing: Story = {
  args: { text: Array.from({ length: 30 }, (_, i) => `Line ${i + 1}`).join('\n') },
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByRole('button', { name: 'Expand Instructions' }))

    await expect(within(document.body).getByRole('dialog', { name: 'Instructions' })).toHaveTextContent('Line 30')
  },
}
