import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, screen, userEvent, waitFor } from 'storybook/test'
import { CLIApprovalPage } from './cli-approval-page'

const meta = {
  title: 'Pages/Auth/CLIApprovalPage',
  component: CLIApprovalPage,
  parameters: { layout: 'fullscreen' },
} satisfies Meta<typeof CLIApprovalPage>

export default meta
type Story = StoryObj<typeof meta>

/** On a short screen the card is taller than the screen, so the frame scrolls under its buttons. */
export const GrantsTallerThanScreen: Story = {
  globals: { viewport: { value: 'mobile1' } },
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByLabelText(/^Organisation/))
    await userEvent.click(await screen.findByRole('option', { name: 'Analytical Engines' }))
    await canvas.findByRole('heading', { name: /Organisation permissions/ })

    const title = canvas.getByRole('heading', { level: 1 })
    const lastGrant = canvas.getAllByRole('checkbox').at(-1)!
    title.scrollIntoView()
    await expect(title.getBoundingClientRect().top).toBeGreaterThanOrEqual(0)
    await expect(lastGrant.getBoundingClientRect().top).toBeGreaterThan(window.innerHeight)

    // Scripts and keyboard focus can scroll an `overflow: hidden` page, so only
    // a real wheel proves that a person can.
    const { userEvent: browser } = await import('vitest/browser')
    await browser.wheel(canvas.getByRole('main'), { delta: { y: 2000 } })
    const footer = canvas.getByRole('button', { name: 'Approve' }).parentElement!
    await waitFor(() => expect(lastGrant.getBoundingClientRect().bottom).toBeLessThanOrEqual(footer.getBoundingClientRect().top))

    title.scrollIntoView()
    lastGrant.focus()
    await waitFor(() => expect(lastGrant.getBoundingClientRect().bottom).toBeLessThanOrEqual(footer.getBoundingClientRect().top))
  },
}

/** The buttons stay pinned over the grants, so a grant behind them must take neither the focus nor a click. */
export const GrantsBehindButtons: Story = {
  globals: { viewport: { value: 'mobile1' } },
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByLabelText(/^Organisation/))
    await userEvent.click(await screen.findByRole('option', { name: 'Analytical Engines' }))
    const grant = await canvas.findByRole('checkbox', { name: 'All permissions for sessions' })
    const footer = canvas.getByRole('button', { name: 'Approve' }).parentElement!
    const frame = canvas.getByRole('main')

    frame.scrollTop += grant.getBoundingClientRect().top - footer.getBoundingClientRect().top - 20
    const { left, top, width, height } = grant.getBoundingClientRect()
    await expect(top).toBeGreaterThan(footer.getBoundingClientRect().top)
    await expect(document.elementFromPoint(left + width / 2, top + height / 2)).toBe(footer)

    grant.focus()
    await waitFor(() => expect(grant.getBoundingClientRect().bottom).toBeLessThanOrEqual(footer.getBoundingClientRect().top))
  },
}

/** Select all fills one list and leaves the other alone. */
export const SelectAllGrants: Story = {
  play: async ({ canvas }) => {
    await userEvent.click(await canvas.findByLabelText(/^Organisation/))
    await userEvent.click(await screen.findByRole('option', { name: 'Analytical Engines' }))
    await userEvent.click(await canvas.findByRole('button', { name: 'Select all project permissions' }))

    await expect(canvas.getByText('5 selected')).toBeVisible()
    await expect(canvas.getByText('0 selected')).toBeVisible()

    await userEvent.click(canvas.getByRole('button', { name: 'Clear all project permissions' }))
    await expect(canvas.getAllByText('0 selected')).toHaveLength(2)
  },
}
