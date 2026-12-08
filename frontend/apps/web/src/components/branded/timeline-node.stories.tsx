import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { expect, userEvent } from 'storybook/test'
import { RailNode, TimelineRail } from './timeline-rail'
import { TimelineNode } from './timeline-node'

const meta = {
  title: 'Branded/TimelineNode',
  component: TimelineNode,
  tags: ['ai-generated'],
  args: { title: 'search_repo: failed' },
} satisfies Meta<typeof TimelineNode>

export default meta
type Story = StoryObj<typeof meta>

export const Landed: Story = {
  render: () => (
    <TimelineRail>
      <RailNode tone="ok" isLast>
        <TimelineNode identity="run-14" title="read_file: completed" time="10:42:08" state={{ word: 'Completed', tone: 'ok' }} detail="812ms" />
      </RailNode>
    </TimelineRail>
  ),
}

function Disclosing() {
  const [open, setOpen] = useState(false)
  return (
    <TimelineRail>
      <RailNode tone="err" shape="ring" isLast>
        <TimelineNode
          identity="run-14"
          title="search_repo: failed"
          time="11:02:40"
          state={{ word: 'Failed', tone: 'err' }}
          detail="no matches in apps/web/src"
          open={open}
          onToggle={() => setOpen(!open)}
        >
          <p className="text-meta text-fg-2">search_repo could not find any files matching the query.</p>
        </TimelineNode>
      </RailNode>
    </TimelineRail>
  )
}

/** The disclosure leads the row and reveals the body under it. */
export const OpensItsDetail: Story = {
  render: () => <Disclosing />,
  play: async ({ canvas }) => {
    await userEvent.click(canvas.getByRole('button', { name: /search_repo: failed/ }))
    await expect(canvas.getByText('search_repo could not find any files matching the query.')).toBeVisible()
  },
}
