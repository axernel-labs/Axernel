import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { Tabs, TabsContent, TabsList, TabsTrigger } from './tabs'

const meta = {
  title: 'Primitives/Tabs',
  component: Tabs,
  tags: ['ai-generated'],
} satisfies Meta<typeof Tabs>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {
  render: () => (
    <Tabs defaultValue="overview" className="w-[420px]">
      <TabsList>
        <TabsTrigger value="overview">Overview</TabsTrigger>
        <TabsTrigger value="activity">Activity</TabsTrigger>
        <TabsTrigger value="details">Details</TabsTrigger>
      </TabsList>
      <TabsContent value="overview" className="text-sm text-fg-2">
        3 runs completed, all successful.
      </TabsContent>
      <TabsContent value="activity" className="text-sm text-fg-2">
        No activity in the selected run.
      </TabsContent>
      <TabsContent value="details" className="text-sm text-fg-2">
        Usage, deadlines, checkpoint status, and raw events.
      </TabsContent>
    </Tabs>
  ),
}

export const Disabled: Story = {
  render: () => (
    <Tabs defaultValue="overview" className="w-[420px]">
      <TabsList>
        <TabsTrigger value="overview">Overview</TabsTrigger>
        <TabsTrigger value="activity" disabled>Activity</TabsTrigger>
      </TabsList>
      <TabsContent value="overview" className="text-sm text-fg-2">
        Overview content.
      </TabsContent>
      <TabsContent value="activity">Unreachable.</TabsContent>
    </Tabs>
  ),
}

// D13/D14 + no filled brand pills: the active tab is an ink wash, not a
// brand/orange fill, and nothing scales or translates on selection.
export const ActiveStateIsInkNotBrand: Story = {
  render: () => (
    <Tabs defaultValue="overview" className="w-[420px]">
      <TabsList>
        <TabsTrigger value="overview">Overview</TabsTrigger>
        <TabsTrigger value="activity">Activity</TabsTrigger>
      </TabsList>
      <TabsContent value="overview">Overview content.</TabsContent>
      <TabsContent value="activity">Activity content.</TabsContent>
    </Tabs>
  ),
  play: async ({ canvas }) => {
    const active = canvas.getByRole('tab', { name: 'Overview' })
    await expect(active).toHaveAttribute('data-state', 'active')
    const style = getComputedStyle(active)
    const probe = document.createElement('div')
    probe.style.color = getComputedStyle(document.documentElement).getPropertyValue('--brand').trim()
    document.body.appendChild(probe)
    const brandColor = getComputedStyle(probe).color
    probe.remove()
    await expect(style.backgroundColor).not.toBe(brandColor)
  },
}
