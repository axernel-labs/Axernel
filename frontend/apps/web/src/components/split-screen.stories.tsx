import { useState } from 'react'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor } from 'storybook/test'
import { Button } from '@/components/ui/button'
import { SplitScreen } from './split-screen'

function GrowingPanel() {
  const [count, setCount] = useState(40)
  const [working, setWorking] = useState(true)
  async function finish() {
    setWorking(false)
    await new Promise((resolve) => setTimeout(resolve, 100))
    setCount(count + 10)
  }
  return (
    <div className="h-[500px]">
      <SplitScreen
        title="Weekly notes"
        actions={
          <>
            <Button onClick={() => setCount(count + 10)}>Add steps</Button>
            <Button onClick={() => void finish()}>Finish</Button>
          </>
        }
        aside={
          <>
            {Array.from({ length: count }, (_, index) => (
              <p key={index}>{`Step ${index + 1}`}</p>
            ))}
            {working && <p className="h-20">Working</p>}
          </>
        }
        asideLabel="Activity"
        asideLatest="run-1"
      >
        Answer
      </SplitScreen>
    </div>
  )
}

const meta = { title: 'Branded/SplitScreen', component: GrowingPanel } satisfies Meta<typeof GrowingPanel>

export default meta
type Story = StoryObj<typeof meta>

const scrollerOf = (step: HTMLElement) => step.parentElement!.parentElement!
const toEnd = (scroller: HTMLElement) => scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight

/** The panel opens at the end and follows it; a reader who scrolled up stays put. */
export const FollowsLatest: Story = {
  play: async ({ canvas }) => {
    // A font that arrives late changes the height of every step.
    await document.fonts.ready
    const scroller = scrollerOf(canvas.getByText('Step 1'))
    const add = canvas.getByRole('button', { name: 'Add steps' })
    await waitFor(() => expect(toEnd(scroller)).toBeLessThanOrEqual(24))
    await userEvent.click(add)
    await canvas.findByText('Step 50')
    await waitFor(() => expect(toEnd(scroller)).toBeLessThanOrEqual(24))

    scroller.scrollTop = 100
    const jump = await canvas.findByRole('button', { name: 'Jump to latest' })
    await userEvent.click(add)
    await canvas.findByText('Step 60')
    await expect(scroller.scrollTop).toBe(100)

    await userEvent.click(jump)
    await waitFor(() => expect(toEnd(scroller)).toBeLessThanOrEqual(24))
  },
}

/** Content that shrinks and then grows is not the reader leaving. */
export const FollowsPastAShrink: Story = {
  play: async ({ canvas }) => {
    // A font that arrives late changes the height of every step.
    await document.fonts.ready
    const scroller = scrollerOf(canvas.getByText('Step 1'))
    await waitFor(() => expect(toEnd(scroller)).toBeLessThanOrEqual(24))
    await userEvent.click(canvas.getByRole('button', { name: 'Finish' }))
    await canvas.findByText('Step 50')
    await waitFor(() => expect(toEnd(scroller)).toBeLessThanOrEqual(24))
    await expect(canvas.queryByRole('button', { name: 'Jump to latest' })).not.toBeInTheDocument()
  },
}
