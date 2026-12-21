import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent } from 'storybook/test'
import { RunEventType, RunStatusPhase, RunUsageState, type components } from '@/api/contract'
import type { Run } from '@/api/runs'
import { CONNECTED, STREAM_ERRORED, WAITING } from '@/calc/connection-state'
import { applyRunEvent, initialActivity } from '@/calc/run-activity'
import { previewRuns } from '@/preview/handlers/runs'
import { RunTurn } from './run-turn'

type RunEvent = components['schemas']['RunEvent']

const completed = previewRuns()[0]

function run(overrides: Partial<Run>, status: Partial<Run['status']> = {}): Run {
  return { ...completed, ...overrides, status: { phase: RunStatusPhase.Running, ...status } }
}

function activity(texts: string[]) {
  const events: RunEvent[] = [
    { runId: 'r', runAttempt: 1, sequence: 1, timestamp: completed.createdAt, type: RunEventType.session_ready },
    { runId: 'r', runAttempt: 1, sequence: 2, timestamp: completed.createdAt, type: RunEventType.execution_started },
    ...texts.map((text, index) => ({ runId: 'r', runAttempt: 1, sequence: index + 3, timestamp: completed.createdAt, type: RunEventType.assistant_message, text, truncated: false })),
  ]
  return events.reduce((state, event) => applyRunEvent(state, event), initialActivity)
}

const meta = {
  title: 'Features/Sessions/RunTurn',
  component: RunTurn,
  args: {
    run: completed,
    number: 1,
    activity: activity(['Reading the merged pull requests.']),
    connection: CONNECTED,
    rawEvents: [],
    outputSchema: { type: 'object', properties: { summary: { type: 'string' } } },
    artifactRequirements: [{ name: 'notes', fileName: 'notes.md', required: false }],
    checkpointEnabled: true,
    repliedQuestions: [],
    panel: null,
    onShowSteps: () => {},
  },
  decorators: [
    (Story) => (
      <div className="max-w-[860px] p-6">
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof RunTurn>

export default meta
type Story = StoryObj<typeof meta>

/** A finished run: input, output, the artifact it published, its checkpoint
 *  and usage, each its own line. */
export const Completed: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('region', { name: 'Answer' })).toHaveTextContent('Release 4.2 adds organisation switching.')
    await expect(canvas.getByText('Checkpoint saved, 4.0 KB')).toBeVisible()
  },
}

/** Watching a run: the phase rail, the connection line and the feed are three
 *  elements. */
export const Running: Story = {
  args: { run: run({ usage: undefined }, { executionStartedAt: new Date().toISOString() }), connection: WAITING },
  play: async ({ canvas }) => {
    await expect(canvas.getByText('Waiting for live activity')).toBeVisible()
  },
}

export const Failed: Story = {
  args: {
    run: run(
      { usage: { ...completed.usage!, state: RunUsageState.RUN_USAGE_STATE_PENDING } },
      { phase: RunStatusPhase.Failed, executionStartedAt: completed.createdAt, failure: { code: 'MODEL_FAILED', message: 'The model provider answered 500 three times.' } },
    ),
  },
  play: async ({ canvas }) => {
    await expect(canvas.getByText('MODEL_FAILED')).toBeVisible()
    await expect(canvas.getByText('Running')).toBeVisible()
  },
}

export const Cancelled: Story = {
  args: { run: run({ cancellationRequestedAt: completed.createdAt }, { phase: RunStatusPhase.Cancelled, completedAt: completed.updatedAt }) },
}

/** The agent's questions stand where its output would be. */
export const NeedsInput: Story = {
  args: { run: run({}, { phase: RunStatusPhase.Completed, submission: { needsInput: { questions: [{ id: 'q1', prompt: 'Which release do you mean?' }] } } }) },
}

/** The stored events went with the sandbox: said where the feed would be,
 *  never about the run. */
export const ActivityGone: Story = {
  args: { activity: initialActivity, connection: STREAM_ERRORED },
}

/** An answer with a list reads as a headline and entries, not as JSON. */
export const ListAnswer: Story = {
  args: {
    run: run({}, {
      phase: RunStatusPhase.Completed,
      submission: {
        result: {
          value: {
            headline: 'Eight fixes have merged since v1.9.1.',
            latestRelease: 'v1.9.1',
            riskyIssues: Array.from({ length: 7 }, (_, index) => ({ reason: 'A server can crash the client.', title: `Client aborts ${index + 1}`, number: 1600 + index })),
          },
        },
      },
    }),
    outputSchema: undefined,
  },
  play: async ({ canvas }) => {
    await expect(canvas.getByRole('heading', { name: 'Risky issues' })).toBeVisible()
    await expect(canvas.queryByText('Client aborts 7')).not.toBeInTheDocument()
    await userEvent.click(canvas.getByRole('button', { name: 'Show all 7' }))
    await expect(canvas.getByText('Client aborts 7')).toBeVisible()
    await userEvent.click(canvas.getByRole('button', { name: 'Show JSON' }))
    await expect(canvas.getByRole('region', { name: 'Answer' })).toHaveTextContent('"latestRelease"')
  },
}
