import { useState } from 'react'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { Alert, AlertDescription } from './alert'
import { Button } from './button'
import { Input } from './input'
import { Label } from './label'
import {
  Drawer,
  DrawerActions,
  DrawerBody,
  DrawerContent,
  DrawerFooter,
  DrawerHeader,
  DrawerTrigger,
} from './drawer'

const meta = {
  title: 'Primitives/Drawer',
  component: Drawer,
  tags: ['ai-generated'],
} satisfies Meta<typeof Drawer>

export default meta
type Story = StoryObj<typeof meta>

const field = (label: string, value: string, id: string, hint?: string) => (
  <div key={id} className="flex flex-col gap-1.5">
    <Label htmlFor={id}>{label}</Label>
    <Input id={id} defaultValue={value} />
    {hint && <p className="text-fg-2 text-meta">{hint}</p>}
  </div>
)

/** form: 480. One column, and the great majority of what the product asks for. */
export const Form: Story = {
  render: () => (
    <Drawer defaultOpen>
      <DrawerTrigger asChild>
        <Button>New connection</Button>
      </DrawerTrigger>
      <DrawerContent size="form">
        <DrawerHeader
          title="New connection"
          description="The org token used to authenticate every request from this browser."
        />
        <DrawerBody>
          {field('Label', 'Production', 'd-name')}
          {field('Description', '', 'd-desc')}
          {field('Token', 'sk-live-4f2a9c00', 'd-value', 'Stored in this browser only. Never shown again once saved.')}
        </DrawerBody>
        <DrawerFooter>
          <DrawerActions>
            <Button variant="outline">Cancel</Button>
            <Button>Save connection</Button>
          </DrawerActions>
        </DrawerFooter>
      </DrawerContent>
    </Drawer>
  ),
}

/**
 * work: 640, with a long form and a failure.
 *
 * The two things this proves: the body scrolls under a fixed border, and the
 * error sits in the footer band where the scroll cannot take it away.
 */
export const LongFormWithError: Story = {
  render: () => (
    <Drawer defaultOpen>
      <DrawerTrigger asChild>
        <Button>New environment</Button>
      </DrawerTrigger>
      <DrawerContent size="work">
        <DrawerHeader
          title="New environment"
          description="A container image and its resources, ready for any agent to pin."
        />
        <DrawerBody>
          {field('Name', 'node-20', 'o-name')}
          {field('Image', 'ghcr.io/acme/node:20', 'o-path')}
          {field('Description', 'Node 20 with pnpm.', 'o-ret')}
          {field('CPU', '1', 'o-region')}
          {field('Memory (MiB)', '2048', 'o-endpoint')}
          {field('Variable', 'NODE_ENV=production', 'o-akid')}
          {field('Tool', 'pnpm', 'o-sak')}
          {field('Owner', 'Project', 'o-class')}
        </DrawerBody>
        <DrawerFooter>
          <Alert variant="destructive">
            <AlertDescription>
              An environment named node-20 already exists: pick another name, or
              edit the existing one.
            </AlertDescription>
          </Alert>
          <DrawerActions>
            <Button variant="outline">Cancel</Button>
            <Button>Create environment</Button>
          </DrawerActions>
        </DrawerFooter>
      </DrawerContent>
    </Drawer>
  ),
}

/**
 * The bands are the design, so they are asserted rather than eyeballed: the two
 * borders are real, the body is the only thing that scrolls, and the error sits
 * outside it.
 */
export const BandsAreMeasured: Story = {
  ...LongFormWithError,
  play: async () => {
    const body = within(document.body)
    const drawer = await body.findByRole('dialog')
    // The enter animation slides from the right; measured mid-flight every
    // number is wrong, so wait for it to settle.
    await Promise.all(drawer.getAnimations().map((a) => a.finished))

    const header = drawer.querySelector('[data-slot="drawer-header"]')!
    const scroll = drawer.querySelector('[data-slot="drawer-body"]')!
    const footer = drawer.querySelector('[data-slot="drawer-footer"]')!

    // Both rules are permanent: not affordances that appear on overflow.
    //
    // The header's is an INSET SHADOW (`sheet-edge-b`), not a border, and that
    // is the point of asserting it here: a `border-b` is part of the box, so a
    // band that pays 16 at the foot measures 17. Beside a peer sheet that 1px
    // is visible: the sheet header across the gutter draws the same line the
    // same way, and a border put the two hairlines a pixel out of step.
    await expect(getComputedStyle(header).boxShadow).toContain('inset')
    await expect(getComputedStyle(header).borderBottomWidth).toBe('0px')
    await expect(getComputedStyle(footer).borderTopWidth).toBe('1px')

    // Three bands, flush: no gaps between them.
    await expect(
      Math.round(scroll.getBoundingClientRect().top - header.getBoundingClientRect().bottom)
    ).toBe(0)
    await expect(
      Math.round(footer.getBoundingClientRect().top - scroll.getBoundingClientRect().bottom)
    ).toBe(0)

    // The body is the band that gives. Whether it happens to overflow depends
    // on the content, so what is asserted is the structure that makes it able
    // to: the drawer is exactly viewport height, and the three bands account
    // for all of it, so any surplus content has to scroll inside the middle
    // one rather than push the footer off the bottom.
    await expect(getComputedStyle(scroll).overflowY).toBe('auto')
    const viewportH = document.documentElement.clientHeight
    await expect(Math.round(drawer.getBoundingClientRect().height)).toBe(viewportH)
    await expect(
      Math.round(
        header.getBoundingClientRect().height +
          scroll.getBoundingClientRect().height +
          footer.getBoundingClientRect().height
      )
    ).toBe(viewportH)

    // The error is in the footer band, so the scroll cannot take it away.
    await expect(footer.contains(body.getByText(/already exists/i))).toBe(true)

    // Square on every corner, and flush to the right edge. The inner edge is
    // held by the border and the scrim, not by a radius.
    const cs = getComputedStyle(drawer)
    await expect(cs.borderTopLeftRadius).toBe('0px')
    await expect(cs.borderBottomLeftRadius).toBe('0px')
    await expect(cs.borderLeftWidth).toBe('1px')
    await expect(Math.round(drawer.getBoundingClientRect().right)).toBe(
      Math.round(document.documentElement.clientWidth)
    )
  },
}

/**
 * **The header owns the whole top band: heading and close.**
 *
 * The path is the way back, so the phrase starts on the header's own 20
 * column, the same x as the body beneath it.
 */
export const TheHeaderOwnsTheBand: Story = {
  render: () => (
    <Drawer defaultOpen>
      <DrawerContent size="work">
        <DrawerHeader steps={['New agent', 'Choose an environment']} />
        <DrawerBody>{field('Name', 'Release notes writer', 'n')}</DrawerBody>
      </DrawerContent>
    </Drawer>
  ),
  play: async () => {
    const drawer = await within(document.body).findByRole('dialog')
    await Promise.all(drawer.getAnimations().map((a) => a.finished))
    const header = drawer.querySelector('[data-slot="drawer-header"]') as HTMLElement
    const box = header.getBoundingClientRect()

    const close = within(header).getByRole('button', { name: 'Close' })
    const path = header.querySelector('[data-slot="drawer-path"]') as HTMLElement

    // No arrow. There is exactly one control in the band now.
    await expect(within(header).queryByRole('button', { name: 'Back' })).toBeNull()
    await expect(within(header).getAllByRole('button')).toHaveLength(1)

    // The close is the 32 rung at radius 8: `size="icon"` on the ordinary
    // Button, not a second component built to look like one.
    const r = close.getBoundingClientRect()
    await expect(Math.round(r.width)).toBe(32)
    await expect(Math.round(r.height)).toBe(32)
    await expect(getComputedStyle(close).borderRadius).toBe('8px')

    // **The path starts on the 20 column.**
    await expect(Math.round(path.getBoundingClientRect().left - box.left)).toBe(20)
    await expect(Math.round(box.right - r.right)).toBe(20)

    // The close is IN the flow, so nothing can sit under it: the heading's
    // right edge never reaches the button's left edge.
    await expect(path.getBoundingClientRect().right).toBeLessThanOrEqual(r.left)

    // Exactly one title in the dialog: the current step is it.
    await expect(drawer.querySelectorAll('[data-slot="drawer-title"]')).toHaveLength(1)
  },
}

/**
 * **The crumb is the back button.** A step behind you is a target; the step you
 * are on is not, and neither is a crumb with nowhere to go.
 *
 * It stays `fg-muted` at rest and inks on approach: the tier is what says
 * "behind you", and lifting it would put two crumbs at the current step's ink.
 */
export const CrumbsGoBack: Story = {
  render: function Render() {
    const [step, setStep] = useState(2)
    return (
      <Drawer defaultOpen>
        <DrawerContent size="work">
          <DrawerHeader
            steps={
              step === 1
                ? ['New agent', 'Choose an environment']
                : [{ label: 'New agent', onClick: () => setStep(1) }, 'Pick an environment']
            }
          />
          <DrawerBody>{field('Name', 'Release notes writer', 'n')}</DrawerBody>
        </DrawerContent>
      </Drawer>
    )
  },
  play: async () => {
    const drawer = await within(document.body).findByRole('dialog')
    await Promise.all(drawer.getAnimations().map((a) => a.finished))
    const path = () => drawer.querySelector('[data-slot="drawer-path"]') as HTMLElement

    // Step two: the earlier crumb is a real button, the current one is the title.
    const crumb = within(path()).getByRole('button', { name: 'New agent' })
    await expect(within(path()).queryByRole('button', { name: 'Pick an environment' })).toBeNull()

    await userEvent.click(crumb)

    // Step one: `Choose an environment` is now the title, and `New agent` went
    // dead: it points at the screen you are already on.
    await expect(await within(path()).findByText('Choose an environment')).toBeVisible()
    await expect(within(path()).queryByRole('button', { name: 'New agent' })).toBeNull()
  },
}

/**
 * **An unbreakable string never widens the panel.**
 *
 * A grid item's automatic minimum size is its min-content on both axes, so a
 * band holding a 56-character name set the column track wider than the drawer
 * and every band stretched to match: measured at 480, the track went to 522
 * and the body carried its 20px inset 42px past the panel's own edge. The
 * column is `minmax(0,1fr)`, so the bands shrink and their own `truncate`
 * decides what is shown.
 */
export const ALongTitleDoesNotWidenTheDrawer: Story = {
  render: () => (
    <Drawer defaultOpen>
      <DrawerContent size="form">
        <DrawerHeader
          title="production-release-notes-writer-for-platform-migration-retro-primary"
          description="openrouter/anthropic.claude-3-7-sonnet-20250219-extended-context-window-v1"
        />
        <DrawerBody>
          <span className="min-w-0 truncate font-mono text-meta">
            chk-01J9Z4XK7QW3B8N2M6P5R1T0YV-release-notes-writer-primary-checkpoint
          </span>
        </DrawerBody>
      </DrawerContent>
    </Drawer>
  ),
  play: async () => {
    const drawer = await within(document.body).findByRole('dialog')
    await Promise.all(drawer.getAnimations().map((a) => a.finished))
    const panel = drawer.getBoundingClientRect()
    await expect(Math.round(panel.width)).toBe(480)

    for (const slot of ['drawer-header', 'drawer-body']) {
      const band = drawer.querySelector(`[data-slot="${slot}"]`) as HTMLElement
      const box = band.getBoundingClientRect()
      // The band stays inside the panel: its right edge never passes the
      // panel's, and it is never wider than the panel's content box.
      await expect(box.right).toBeLessThanOrEqual(panel.right)
      await expect(box.width).toBeLessThanOrEqual(panel.width)
    }
  },
}
