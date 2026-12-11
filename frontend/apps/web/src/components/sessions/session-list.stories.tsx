import type { Meta, StoryObj } from '@storybook/react-vite'
import { SessionState } from '@/api/contract'
import { previewRuns } from '@/preview/handlers/runs'
import { previewSessions } from '@/preview/handlers/sessions'
import { PREVIEW_AGENT_ID } from '@/preview/respond'
import { SessionList } from './session-list'

const [session] = previewSessions()
const [run] = previewRuns()

const meta = {
  title: 'Features/Sessions/SessionList',
  component: SessionList,
  args: {
    status: 'ready',
    sessions: [
      session,
      { ...session, id: 's2', name: 'Capital cities research', state: SessionState.SESSION_STATE_RUNNING, latestRunId: undefined },
      { ...session, id: 's3', name: 'Which capital', state: SessionState.SESSION_STATE_REQUIRES_ACTION },
      { ...session, id: 's4', name: 'Curl probe', state: SessionState.SESSION_STATE_CLOSED },
    ],
    agentNames: new Map([[PREVIEW_AGENT_ID, 'Release notes writer']]),
    lastRuns: new Map([[run.id, run]]),
    filtered: false,
    page: 1,
    totalPages: 1,
    hasAgents: true,
    onPageChange: () => {},
    onRowClick: () => {},
    onReload: () => {},
  },
} satisfies Meta<typeof SessionList>

export default meta
type Story = StoryObj<typeof meta>

export const Populated: Story = {}
/** The bar stays while the next page loads. */
export const Paged: Story = { args: { page: 2, totalPages: 3 } }
export const PagedLoading: Story = { args: { page: 2, totalPages: 3, status: 'loading' } }
export const Loading: Story = { args: { status: 'loading' } }
export const Empty: Story = { args: { sessions: [] } }
export const NoAgentYet: Story = { args: { sessions: [], hasAgents: false } }
export const NoMatch: Story = { args: { sessions: [], filtered: true } }
export const LoadFailed: Story = { args: { status: 'error' } }
