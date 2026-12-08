import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { BarSeries, type SeriesBar } from './bar-series'

const RUNS = [3, 0, 5, 8, 2, 0, 0, 6, 12, 9, 4, 0, 7, 10]

function bars(values: number[]): SeriesBar[] {
  return values.map((value, index) => ({ key: `day-${index}`, label: `Mar ${index + 1}`, value, detail: `${value} runs` }))
}

const meta = {
  title: 'Branded/BarSeries',
  component: BarSeries,
  tags: ['ai-generated'],
  args: { bars: bars(RUNS), caption: 'Runs per day', valueHeading: 'Runs', emptyLabel: 'No runs in these 14 days' },
  decorators: [(Story) => <div className="w-[640px]">{Story()}</div>],
} satisfies Meta<typeof BarSeries>

export default meta
type Story = StoryObj<typeof meta>

/** The same series is a table for a screen reader, and the axis rounds the peak up to three even steps. */
export const Populated: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('table', { name: 'Runs per day' })).toBeInTheDocument()
    await expect(canvas.getAllByRole('row')).toHaveLength(RUNS.length + 1)
    await expect(canvas.getByText('15')).toBeVisible()
    await expect(canvas.getByTitle('Mar 9 · 12 runs')).toBeVisible()
  },
}

export const AllQuiet: Story = {
  args: { bars: bars(RUNS.map(() => 0)) },
  play: async ({ canvas }) => {
    await expect(canvas.getByText('No runs in these 14 days')).toBeVisible()
  },
}

/** Thirty bars keep a visible width and the labels stay five. */
export const ThirtyDays: Story = { args: { bars: bars([...RUNS, ...RUNS, 1, 3]) } }
