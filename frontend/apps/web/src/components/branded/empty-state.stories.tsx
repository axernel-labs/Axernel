import type { Meta, StoryObj } from '@storybook/react-vite'
import { Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { EmptyState, SearchGlyph } from './empty-state'

const meta = {
  title: 'Branded/EmptyState',
  component: EmptyState,
  args: { title: 'No sessions yet' },
} satisfies Meta<typeof EmptyState>

export default meta
type Story = StoryObj<typeof meta>

/** First run: says what the noun is and offers the one action that fills it. */
export const FirstRun: Story = {
  args: {
    title: 'No sessions yet',
    description: 'A session is a conversation with one agent: it pins an agent version and holds an ordered series of runs.',
    action: (
      <Button>
        <Plus />
        New session
      </Button>
    ),
  },
}

/** A filter that matched nothing: small mark, and a way back. */
export const NoResults: Story = {
  args: {
    icon: <SearchGlyph />,
    title: 'No sessions match',
    description: 'Try a different search, or clear the filters.',
    action: <Button variant="secondary">Clear filters</Button>,
  },
}

/** Read-only members get the explanation without an action they cannot take. */
export const NoAction: Story = {
  args: {
    icon: <SearchGlyph />,
    title: 'No sessions match',
    description: 'Try a different search, or clear the filters.',
  },
}

/** Long copy must stay centred and readable rather than running the full width. */
export const LongDescription: Story = {
  args: {
    title: 'No sessions yet',
    description:
      'A session is a conversation with one agent: it pins an agent version at creation, keeps continuity between runs through the sandbox or a saved checkpoint, and holds every run, answer and checkpoint until you close it.',
    action: <Button>New session</Button>,
  },
}

/**
 * **The floor: title only.** Last in the list on purpose: sitting first it
 * read as an older, pre-artwork version of the component rather than as the
 * one case that has nothing to draw. Nothing in the product ships this shape;
 * it is here so the component's minimum is visible.
 */
export const TitleOnly: Story = {}
