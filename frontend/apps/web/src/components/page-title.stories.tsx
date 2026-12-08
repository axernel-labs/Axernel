import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, within } from 'storybook/test'
import { PageTitle } from './page-title'
import { RenameableTitle } from './renameable-title'

const meta = {
  title: 'Primitives/PageTitle',
  component: PageTitle,
  tags: ['ai-generated'],
} satisfies Meta<typeof PageTitle>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {
  args: { children: 'Release notes writer' },
}

/**
 * The trail's last segment has two shapes: a fixed name and a renameable one.
 * Rendering them side by side is not the test; asserting they compute to the
 * same size is, since a screenshot would look fine even if the two disagreed.
 */
export const BothShapesMatch: Story = {
  args: { children: 'Release notes writer' },
  render: () => (
    <div className="flex items-center gap-4">
      <PageTitle>Release notes writer</PageTitle>
      <RenameableTitle name="Release notes writer" onRename={async () => {}} />
    </div>
  ),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const fixed = canvasElement.querySelector('[data-slot="page-title"]') as HTMLElement
    const renameable = canvas.getByRole('button', { name: /Rename Release notes writer/ })

    const a = getComputedStyle(fixed)
    const b = getComputedStyle(renameable)

    // The rung itself, so a wrong value fails rather than merely differing.
    await expect(a.fontSize).toBe('14px')
    await expect(a.fontWeight).toBe('500')

    // And the two shapes agree: this is what actually broke.
    await expect(b.fontSize).toBe(a.fontSize)
    await expect(b.fontWeight).toBe(a.fontWeight)
  },
}

/**
 * A name with nowhere to break, at the width the sheet header actually gives
 * it. The title truncates; it never pushes the row's fact off the far edge.
 */
export const LongName: Story = {
  args: { children: 'production-release-notes-writer-for-platform-migration-retro' },
  render: (args) => (
    <div className="w-[280px] truncate">
      <PageTitle className="truncate">{args.children}</PageTitle>
    </div>
  ),
}
