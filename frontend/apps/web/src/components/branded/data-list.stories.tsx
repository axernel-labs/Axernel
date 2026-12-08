import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import {
  DataListActions,
  DataListCell,
  DataListHeader,
  DataListName,
  DataListRow,
  DataListSkeleton,
} from './data-list'

function ListDemo({ onActivate }: { onActivate?: boolean }) {
  return (
    <div className="w-[600px]">
      <DataListHeader columns="1fr 1fr auto" labels={['Name', 'Model', '']} />
      <DataListRow
        columns="1fr 1fr auto"
        onActivate={onActivate ? () => {} : undefined}
        label="Release notes writer"
      >
        <DataListName name="Release notes writer" secondary="Version 4" />
        <DataListCell mono>openrouter/claude-3-7-sonnet</DataListCell>
        <DataListActions>
          <button type="button">Open</button>
        </DataListActions>
      </DataListRow>
      <DataListRow columns="1fr 1fr auto" onActivate={onActivate ? () => {} : undefined} label="Ticket summarizer">
        <DataListName name="Ticket summarizer" secondary="Version 2" />
        <DataListCell mono>openrouter/claude-3-5-haiku</DataListCell>
        <DataListActions>
          <button type="button">Open</button>
        </DataListActions>
      </DataListRow>
    </div>
  )
}

const meta = {
  title: 'Branded/DataList',
  component: ListDemo,
} satisfies Meta<typeof ListDemo>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = { args: {} }

export const ActivatableRows: Story = {
  args: { onActivate: true },
  play: async ({ canvas }) => {
    const row = canvas.getByRole('link', { name: 'Release notes writer' })
    await expect(row).toHaveAttribute('tabIndex', '0')
  },
}

export const Skeleton: Story = {
  render: () => (
    <div className="w-[600px]">
      <DataListHeader columns="1fr 1fr auto" labels={['Name', 'Host', '']} />
      <DataListSkeleton
        columns="1fr 1fr auto"
        shape={[[{ w: 120, h: 4 }, { w: 80, h: 3 }], { w: 140, h: 3 }, null]}
        rows={3}
      />
    </div>
  ),
}
