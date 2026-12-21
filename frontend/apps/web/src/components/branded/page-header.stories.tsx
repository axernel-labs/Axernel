import type { Meta, StoryObj } from '@storybook/react-vite'
import { PageHeader } from './page-header'
import { Button } from '@/components/ui/button'
import { ROUTES } from '@/lib/routes'

const meta = {
  title: 'Branded/PageHeader',
  component: PageHeader,
} satisfies Meta<typeof PageHeader>

export default meta
type Story = StoryObj<typeof meta>

export const List: Story = {
  args: { title: 'Agents', subtitle: '12 in support.', actions: <Button>New agent</Button> },
}

export const Nested: Story = {
  args: {
    title: 'release-notes',
    subtitle: 'Drafts release notes from merged pull requests.',
    back: { to: ROUTES.agents, label: 'Agents' },
    actions: (
      <>
        <Button variant="outline">Edit</Button>
        <Button>Run</Button>
      </>
    ),
  },
}

export const LongTitle: Story = {
  args: { title: 'an-agent-with-a-name-nobody-will-ever-type-twice-because-it-is-far-too-long-to-read', actions: <Button>Run</Button> },
}

/** The line above the title says where the page sits. */
export const WithEyebrow: Story = {
  args: { eyebrow: 'Project in Analytical Engines', title: 'Default', subtitle: 'Set up your agents here, then run them from your code.' },
}
