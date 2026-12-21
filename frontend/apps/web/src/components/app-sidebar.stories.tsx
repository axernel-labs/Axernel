import { useEffect, useState } from 'react'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, within } from 'storybook/test'
import { useNavigate } from 'react-router-dom'
import { AppSidebar } from './app-sidebar'
import { SidebarProvider } from './ui/sidebar'
import { ROUTES } from '@/lib/routes'

// The global preview decorator already supplies a MemoryRouter (nesting a
// second one throws); hop that router to Agents so its `isActive` check
// resolves before rendering.
function SidebarHarness({ collapsed = false }: { collapsed?: boolean }) {
  const navigate = useNavigate()
  const [ready, setReady] = useState(false)
  useEffect(() => {
    navigate(ROUTES.agents, { replace: true })
    setReady(true)
  }, [navigate])
  if (!ready) return null
  return (
    <SidebarProvider defaultOpen={!collapsed}>
      <div className="flex h-[560px]">
        <AppSidebar />
      </div>
    </SidebarProvider>
  )
}

const meta = {
  title: 'Features/AppSidebar',
  component: SidebarHarness,
  tags: ['ai-generated'],
} satisfies Meta<typeof SidebarHarness>

export default meta
type Story = StoryObj<typeof meta>

// The current destination is an ink tint, never brand orange.
export const Expanded: Story = {
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const active = await canvas.findByRole('link', { name: /^agents/i })
    expect(active.className).not.toContain('brand')
    expect(active.getBoundingClientRect().height).toBe(34)
    expectRuleCentred(canvasElement.querySelector<HTMLElement>('[data-slot="sidebar-group-label"]')!)
  },
}

/** The hairline that replaces the group label on the collapsed rail lives
 *  inside the label's own 24px block. Assert the CENTRES agree, not just that
 *  it is present, since "somewhere in the box" is exactly the bug this had. */
function expectRuleCentred(label: HTMLElement) {
  const block = label.parentElement!
  const rule = block.querySelector<HTMLElement>('[aria-hidden]')!
  const b = block.getBoundingClientRect()
  const r = rule.getBoundingClientRect()
  expect(b.height).toBe(24)
  expect(r.height).toBe(1)
  expect(r.width).toBe(16)
  expect(Math.abs((r.top + r.bottom) / 2 - (b.top + b.bottom) / 2)).toBeLessThanOrEqual(0.5)
  expect(Math.abs((r.left + r.right) / 2 - (b.left + b.right) / 2)).toBeLessThanOrEqual(0.5)
}

export const Collapsed: Story = {
  args: { collapsed: true },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement)
    const active = await canvas.findByRole('link', { name: /^agents/i })
    const box = active.getBoundingClientRect()
    expect(box.width).toBe(box.height)

    // This is the state the hairline exists for: it is the only thing left
    // saying where one group ends and the next begins.
    expectRuleCentred(
      canvasElement.querySelector<HTMLElement>('[data-slot="sidebar-group-label"]')!,
    )
  },
}

/** Every destination, in order. */
export const Destinations: Story = {
  play: async ({ canvasElement }) => {
    const content = within(canvasElement.querySelector<HTMLElement>('[data-sidebar="content"]')!)
    const names = content.getAllByRole('link').map((link) => link.textContent?.replace(/\d+$/, '').trim())
    await expect(names).toEqual([
      'Home', 'Agents', 'Sessions', 'Environments', 'Secrets', 'Files', 'Usage', 'Project settings',
      'MCP connections', 'Skills', 'Organisation settings',
    ])
  },
}
