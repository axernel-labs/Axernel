import type { Session } from '@/api/sessions'
import { closeAction, CLOSE_BLOCKED_WHILE_RUNNING } from '@/calc/session-state'
import { PageHeader, StatusChip } from '@/components/branded'
import { CloseSessionAction } from './close-session-action'

/**
 * The `/sessions/:sessionId` header: the session's name comes from the
 * breadcrumb (the page registers it), the agent sits beside it, and the
 * session's state is the page's one fact. The kebab offers Close.
 */
export function SessionHeader({ session, agentName, onClose }: { session: Session; agentName: string; onClose: () => Promise<string | null> }) {
  const action = closeAction(session.state)
  return (
    <PageHeader
      identity={<span className="text-meta text-fg-muted">{agentName}</span>}
      status={<StatusChip domain="session" state={session.state} />}
      actions={action !== 'absent' && <CloseSessionAction onClose={onClose} blockedReason={action === 'blocked' ? CLOSE_BLOCKED_WHILE_RUNNING : undefined} />}
    />
  )
}
