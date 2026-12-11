import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { JsonEditor } from './json-editor'

const meta = {
  title: 'Features/Shared/JsonEditor',
  component: JsonEditor,
  tags: ['ai-generated'],
  args: { label: 'Input JSON', value: '{\n  "a": 1\n}', onChange: () => {} },
} satisfies Meta<typeof JsonEditor>

export default meta
type Story = StoryObj<typeof meta>

export const Valid: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByText('Valid JSON')).toBeVisible()
    await expect(canvas.getByText(/bytes$/)).toBeVisible()
  },
}

export const ParseError: Story = {
  args: { error: 'Unexpected token a in JSON' },
  play: async ({ canvas }) => {
    await expect(canvas.getByText('Unexpected token a in JSON')).toBeVisible()
  },
}

/** Text that parses but says something the caller refuses: the caller names
 *  the line, and the strip carries its reason instead of "syntax error". */
export const ProblemOnALine: Story = {
  args: {
    value: '{\n  "type": "object",\n  "description": "A ticket"\n}',
    error: '"description" is not a supported keyword',
    errorLines: [3],
  },
  play: async ({ canvas }) => {
    await expect(canvas.getByText('Line 3: "description" is not a supported keyword')).toBeVisible()
  },
}

/** The key, the punctuation around it, and the number it names each get
 *  their own token class (`components/ui/json-highlight`), rendered as
 *  separate spans behind the textarea. */
export const Highlighted: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByText('"a":')).toHaveClass('font-medium')
    await expect(canvas.getByText('{')).toHaveClass('text-syntax-punct')
  },
}
