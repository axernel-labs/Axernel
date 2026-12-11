import type { Meta, StoryObj } from '@storybook/react-vite'
import { Label } from './label'
import { Input } from './input'

const meta = {
  title: 'Primitives/Label',
  component: Label,
  tags: ['ai-generated'],
  args: { children: 'Agent name' },
} satisfies Meta<typeof Label>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

export const WithField: Story = {
  render: () => (
    <div className="flex w-72 flex-col gap-1.5">
      <Label htmlFor="repo-name">Agent name</Label>
      <Input id="repo-name" placeholder="Release notes writer" />
    </div>
  ),
}

export const Disabled: Story = {
  render: () => (
    <div className="group flex w-72 flex-col gap-1.5" data-disabled="true">
      <Label htmlFor="repo-name-disabled">Agent name</Label>
      <Input id="repo-name-disabled" placeholder="Release notes writer" disabled />
    </div>
  ),
}
