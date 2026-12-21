import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { ListChecks } from 'lucide-react'
import { NavItem } from './nav-item'
import { SidebarMenu, SidebarProvider } from './ui/sidebar'
import { ROUTES } from '@/lib/routes'
import type { NavItem as NavItemData } from './nav-items'

const item: NavItemData = { label: 'Sessions', path: ROUTES.sessions, icon: ListChecks }

function Harness({ count }: { count?: number }) {
  return (
    <SidebarProvider>
      <div className="w-60">
        <SidebarMenu>
          <NavItem item={item} count={count} />
        </SidebarMenu>
      </div>
    </SidebarProvider>
  )
}

const meta = {
  title: 'Features/NavItem',
  component: Harness,
  tags: ['ai-generated'],
  parameters: { router: { initialEntries: [ROUTES.sessions] } },
} satisfies Meta<typeof Harness>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

/** Active on its own path: reads as a card, not a wash. */
export const Active: Story = {
  play: async ({ canvas }) => {
    const link = canvas.getByRole('link', { name: 'Sessions' })
    await expect(link.getAttribute('data-active')).toBe('true')
  },
}

/** The count is read out with the destination it belongs to. */
export const WithBadge: Story = {
  args: { count: 3 },
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('link', { name: 'Sessions 3' })).toBeVisible()
  },
}
