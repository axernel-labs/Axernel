import type { Meta, StoryObj } from "@storybook/react-vite"
import { StatusChip } from "./status-chip"

const meta = {
  title: "Branded/StatusChip",
  component: StatusChip,
  tags: ["ai-generated"],
  args: { domain: "run", state: "Running" },
} satisfies Meta<typeof StatusChip>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

/** The seven readings a run can have, in the order it moves through them.
 *  Word, glyph and hue are all derived: none of them is a prop. */
export const RunStatus: Story = {
  render: () => (
    <div className="flex flex-wrap items-center gap-2">
      {["Pending", "Preparing", "Running", "Publishing", "Completed", "Failed", "Cancelled"].map((state) => (
        <StatusChip key={state} domain="run" state={state} />
      ))}
    </div>
  ),
}

/** A session's own vocabulary: a session never fails, only its runs do, so
 *  `Closed` colours neutral rather than an error tier. */
export const SessionStatus: Story = {
  render: () => (
    <div className="flex flex-wrap items-center gap-2">
      {["idle", "running", "requires_action", "closed"].map((state) => (
        <StatusChip key={state} domain="session" state={state} />
      ))}
    </div>
  ),
}

/** Inside the 32px control row it actually ships in: it must clear both edges
 *  and must not read as a control you can press. */
export const InAControlRow: Story = {
  render: () => (
    <div className="border-border flex h-8 items-center gap-3 border border-dashed px-2">
      <span className="text-name text-foreground font-medium">Release notes writer</span>
      <StatusChip domain="run" state="Publishing" />
    </div>
  ),
}

/** A word the map has never seen colours `info` and draws no glyph: visibly
 *  unrecognised, never a silent green, never a stand-in mark. */
export const UnknownState: Story = {
  args: { domain: "run", state: "Reticulating" },
}

/** No state at all is neutral, not an error. */
export const NoState: Story = {
  args: { domain: "run", state: undefined },
}
