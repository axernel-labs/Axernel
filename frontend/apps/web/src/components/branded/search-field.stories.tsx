import { useState } from 'react'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { SearchField } from './search-field'
import { Button } from '@/components/ui/button'

/**
 * The one search box in the product.
 *
 * It had no story, and five call sites had each drawn their own copy of it:
 * the Shell toolbar plus four list pages, all
 * running the same `relative` wrapper, the same absolutely-positioned glyph and
 * the same `pl-8`. They matched, which is exactly why it was worth catching:
 * the next change to this field would have moved one of the six and left five
 * behind, and Storybook would have gone on showing the five.
 */
const meta = {
  title: 'Branded/SearchField',
  component: SearchField,
  tags: ['ai-generated'],
  // Every story drives the field through `Harness`, but the component's props
  // are required, so meta carries a set for the type to rest on.
  args: {
    value: '',
    onChange: () => {},
    placeholder: 'Filter sessions…',
    label: 'Filter sessions',
  },
} satisfies Meta<typeof SearchField>

export default meta
type Story = StoryObj<typeof meta>

/** The field is controlled, so every story drives it through real state: a
 *  placeholder that never disappears is not the control anyone ships. */
function Harness({
  width = 300,
  ...props
}: Partial<React.ComponentProps<typeof SearchField>> & { width?: number }) {
  const [value, setValue] = useState(props.value ?? '')
  return (
    <div style={{ width }}>
      <SearchField
        placeholder="Filter sessions…"
        label="Filter sessions"
        {...props}
        value={value}
        onChange={setValue}
      />
    </div>
  )
}

/** The toolbar face: 32 tall, 300 wide, glyph on the field's own 8px inset. */
export const Default: Story = {
  render: () => <Harness />,
}

/**
 * **The placeholder goes the moment you type; the name does not.** The label is
 * an `aria-label`, so the field keeps announcing what it filters after the
 * placeholder that said so has gone.
 */
export const WithValue: Story = {
  render: () => <Harness value="release" />,
  play: async ({ canvas }) => {
    const input = canvas.getByRole('searchbox', { name: 'Filter sessions' })
    await expect(input).toHaveValue('release')
  },
}

/**
 * **8 and 8 at 32px** (§8). The glyph sits on the same left inset as a form
 * field's text, so a search box and the input under it share one leading edge,
 * this was 12 for a while against a 32px field that had already moved to 8, and
 * the single search box in the product began 4px right of everything below it.
 */
export const GlyphSharesTheFieldsInset: Story = {
  render: () => <Harness />,
  play: async ({ canvas, canvasElement }) => {
    const input = canvas.getByRole('searchbox', { name: 'Filter sessions' })
    const glyph = canvasElement.querySelector('svg') as SVGElement
    const row = input.parentElement as HTMLElement
    const rowBox = row.getBoundingClientRect()
    const glyphBox = glyph.getBoundingClientRect()
    // The inset, and the gap between the glyph and where the text starts.
    await expect(Math.round(glyphBox.left - rowBox.left)).toBe(8)
    await expect(Math.round(glyphBox.width)).toBe(16)
    await expect(Math.round(input.getBoundingClientRect().height)).toBe(32)
  },
}

/**
 * **`bare`: no edge, no ring, 40 tall.** The face for a field that owns its
 * surface's focus from the first frame: the canvas picker focuses this box when
 * the popover opens and never lets go, so a focus ring would be lit permanently
 * and report nothing. The glyph shares the row's left edge here rather than
 * centring on the chips below it, which is what keeps it bound to its own
 * placeholder instead of reading as an icon near some text.
 */
export const BareInsideAPanel: Story = {
  render: () => (
    <div className="w-[320px] rounded-lg bg-popover outline outline-border-subtle">
      <Harness bare width={320} placeholder="Search agents…" label="Search agents" />
      <div className="border-t border-border-subtle p-1">
        {['Release notes writer', 'Ticket summarizer', 'Changelog drafter', 'Incident summarizer'].map((name) => (
          <div key={name} className="flex h-8 items-center rounded-md px-2 text-body text-fg-2">
            {name}
          </div>
        ))}
      </div>
    </div>
  ),
  play: async ({ canvas }) => {
    const input = canvas.getByRole('searchbox', { name: 'Search agents' })
    await expect(Math.round(input.parentElement!.getBoundingClientRect().height)).toBe(40)
  },
}

/**
 * **Nothing to search yet: and the field stays.**
 *
 * §9 says a control must not refuse without saying why. It does not say the
 * control has to vanish: the reason is directly beneath it in full, with the fix
 * as a button.
 */
export const NothingToSearchYet: Story = {
  render: () => (
    <div className="flex w-[420px] flex-col gap-6">
      <Harness disabled width={420} placeholder="Filter agents…" label="Filter agents" />
      <div className="flex flex-col items-center gap-3 py-8 text-center">
        <p className="text-body font-medium text-foreground">No connection yet</p>
        <p className="text-meta text-fg-muted">
          Connect a platform token to browse the agents you can start a session with.
        </p>
        <Button variant="outline">Connect a platform</Button>
      </div>
    </div>
  ),
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('searchbox', { name: 'Filter agents' })).toBeDisabled()
  },
}

/** Long queries truncate inside the field rather than widening the toolbar. */
export const LongQuery: Story = {
  render: () => <Harness value="production-release-notes-writer-for-platform-migration" />,
}
