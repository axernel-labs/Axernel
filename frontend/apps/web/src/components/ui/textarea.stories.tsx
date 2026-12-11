import type { Meta, StoryObj } from '@storybook/react-vite'
import { Textarea } from './textarea'

const meta = {
  title: 'Primitives/Textarea',
  component: Textarea,
  tags: ['ai-generated'],
  args: { placeholder: 'Describe the instruction for this run.' },
} satisfies Meta<typeof Textarea>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

export const Filled: Story = {
  args: { defaultValue: 'Summarize the merged pull requests since last Friday into release notes.' },
}

export const Disabled: Story = { args: { disabled: true } }
