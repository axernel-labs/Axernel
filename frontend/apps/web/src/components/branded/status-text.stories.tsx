import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect } from 'storybook/test'
import { StatusText } from './status-text'

const meta = {
  title: 'Branded/StatusText',
  component: StatusText,
  args: { domain: 'run', state: 'Completed' },
} satisfies Meta<typeof StatusText>

export default meta
type Story = StoryObj<typeof meta>

export const Ready: Story = {}
export const Pending: Story = { args: { domain: 'session', state: 'requires_action' } }
export const Failed: Story = { args: { state: 'Failed' } }
export const Cancelled: Story = { args: { state: 'Cancelled' } }

/** An unrecognised word is shown, not swallowed. It must never come back green:
 *  a silent "ready" for a state nobody mapped is the failure mode that hides
 *  a broken run. */
export const UnknownWord: Story = { args: { state: 'Retrying' } }

/** Missing state is neutral, and says so rather than rendering an empty cell. */
export const NoState: Story = { args: { state: null } }

export const EveryRunPhase: Story = {
  render: () => (
    <div className="flex flex-col gap-1">
      {['Pending', 'Preparing', 'Running', 'Publishing', 'Completed', 'Failed', 'Cancelled'].map((s) => (
        <StatusText key={s} domain="run" state={s} />
      ))}
    </div>
  ),
}

/** Machine casing is made readable without losing which word it was:
 *  `Pending` and `Cancelled` are both "neutral", and which
 *  one you are looking at changes what you do next, so the bucket label is
 *  not what renders. */
export const MachineCasingIsHumanised: Story = {
  render: () => (
    <div className="flex flex-col gap-1">
      <StatusText domain="run" state="TimeLimitReached" />
      <StatusText domain="run" state="waiting_to_start" />
      <StatusText domain="run" state="publication_failed" />
    </div>
  ),
  play: async ({ canvas }) => {
    await expect(canvas.getByText('Time limit reached')).toBeInTheDocument()
    await expect(canvas.getByText('Waiting to start')).toBeInTheDocument()
  },
}

/**
 * THE CONTRACT. The defect this component exists to remove is a red row that
 * reads "Healthy", which was reachable because `variant` and the word were two
 * independent props.
 *
 * This asserts the contradiction is *unbuildable*, not merely discouraged:
 * there is no prop that carries a colour, no prop that carries a word, and no
 * `className` to smuggle one in through. The colour is a pure function of the
 * state, so a caller cannot desynchronise them without editing this file.
 */
export const ContradictionIsUnbuildable: Story = {
  render: () => {
    // The escape hatches a caller would reach for, forced past the type system.
    // TypeScript rejects all three; this proves the runtime rejects them too,
    // so the guarantee does not rest on nobody writing `as any`.
    const Forced = StatusText as unknown as (p: Record<string, unknown>) => React.ReactElement
    return (
      <div className="flex flex-col gap-1">
        <StatusText domain="run" state="Failed" />
        <StatusText domain="run" state="Completed" />
        <Forced domain="run" state="Failed" className="text-success" />
        <Forced domain="run" state="Failed" style={{ color: 'green' }} />
        <Forced domain="run" state="Failed" children="Ready" />
      </div>
    )
  },
  play: async ({ canvas }) => {
    const ready = canvas.getByText('Completed')
    const failures = canvas.getAllByText('Failed')

    // 1. The word and the colour come from the same input, so they agree.
    await expect(failures[0]).toHaveAttribute('data-status-variant', 'error')
    await expect(ready).toHaveAttribute('data-status-variant', 'ready')
    await expect(getComputedStyle(failures[0]).color).not.toBe(getComputedStyle(ready).color)

    // 2. The word "Ready" was passed as children and does not exist on screen.
    //    A red row cannot be made to read Ready.
    await expect(canvas.queryByText('Ready')).toBeNull()

    // 3. Every forced variant renders identically to the honest one: the
    //    className, the inline style and the children all fell on the floor.
    await expect(failures).toHaveLength(4)
    const honest = getComputedStyle(failures[0]).color
    for (const el of failures) {
      await expect(getComputedStyle(el).color).toBe(honest)
      await expect(el.getAttribute('style')).toBeNull()
      await expect(el.textContent).toBe('Failed')
    }

    // 4. That colour is the token for the derived variant, not a literal
    //    someone chose. Probed live so it keeps holding as the palette moves.
    const probe = document.createElement('span')
    probe.className = 'text-danger'
    document.body.appendChild(probe)
    const danger = getComputedStyle(probe).color
    probe.remove()
    await expect(honest).toBe(danger)
  },
}

/** §7: status is said once. No dot: a coloured dot plus the word in a column
 *  is saying it twice, and lists are where that slips. */
export const SaysItOnce: Story = {
  args: { state: 'Failed' },
  play: async ({ canvas }) => {
    const el = canvas.getByText('Failed')
    await expect(el.children).toHaveLength(0)
    await expect(el.textContent).toBe('Failed')
    // No chip either: no border, no fill. The colour is the whole signal.
    const style = getComputedStyle(el)
    await expect(parseFloat(style.borderTopWidth)).toBe(0)
    await expect(style.backgroundColor).toBe('rgba(0, 0, 0, 0)')
  },
}

export const LongUnknownStateDoesNotWrap: Story = {
  render: () => (
    <div className="w-24 border border-border p-2">
      <StatusText domain="run" state="preparation_deadline_exceeded" />
    </div>
  ),
}
