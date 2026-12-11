import type { Meta, StoryObj } from '@storybook/react-vite'
import { RailNode, TimelineRail } from './timeline-rail'
import { TimelineNode } from './timeline-node'

const meta = {
  title: 'Branded/TimelineRail',
  component: TimelineRail,
  tags: ['ai-generated'],
  args: { children: null },
} satisfies Meta<typeof TimelineRail>

export default meta
type Story = StoryObj<typeof meta>

/** Solid landed, hollow never finished, spinner in flight: the only three marks (§16). */
export const EveryMark: Story = {
  render: () => (
    <TimelineRail>
      <RailNode tone="ok">
        <TimelineNode identity="run-14" title="read_file: completed" time="10:42:08" state={{ word: 'Completed', tone: 'ok' }} />
      </RailNode>
      <RailNode tone="err" shape="ring">
        <TimelineNode identity="run-14" title="search_repo: failed" time="11:02:40" state={{ word: 'Failed', tone: 'err' }} />
      </RailNode>
      <RailNode tone="amber" shape="spinner" isLast>
        <TimelineNode identity="run-15" title="tool.activity" state={{ word: 'In flight', tone: 'amber' }} />
      </RailNode>
    </TimelineRail>
  ),
}
