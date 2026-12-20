import { RunEventMode, RunEventStatus, RunEventType, type components } from '@/api/contract'

type RunEvent = components['schemas']['RunEvent']

/** When the platform recorded it. */
type Recorded = { at: string }
type TextItem = Recorded & { kind: 'text'; id: string; voice: 'reasoning' | 'message'; text: string; truncated: boolean }
export type ToolState = 'running' | 'succeeded' | 'failed'
export type ToolItem = Recorded & { kind: 'tool'; id: string; callId: string; name: string; state: ToolState; endedAt?: string }
type MarkerItem = Recorded & { kind: 'marker'; id: string; text: string; tone: 'muted' | 'danger' }
export type ActivityItem = TextItem | ToolItem | MarkerItem

export type ActivityState = {
  items: ActivityItem[]
  /** The id of the last applied frame: the resume cursor (`Last-Event-ID`). */
  cursor: string | null
  /** Every frame applied so far, so a replay after a reconnect is a no-op. */
  seen: ReadonlySet<string>
}

export const initialActivity: ActivityState = { items: [], cursor: null, seen: new Set() }

const FINISHED_TEXT: Record<string, string> = {
  [RunEventStatus.completed]: 'The agent finished',
  [RunEventStatus.needs_input]: 'The agent asked for input',
  [RunEventStatus.unable_to_complete]: 'The agent could not complete the request',
  [RunEventStatus.cancelled]: 'The agent stopped: the run was cancelled',
}

function finishedMarker(event: RunEvent, id: string): MarkerItem {
  const at = event.timestamp
  if (event.status === RunEventStatus.failed) return { kind: 'marker', id, at, text: `The agent failed: ${event.error?.message ?? 'no reason given'}`, tone: 'danger' }
  const text = FINISHED_TEXT[event.status ?? ''] ?? 'The agent stopped'
  return { kind: 'marker', id, at, text: event.reason ? `${text} (${event.reason})` : text, tone: 'muted' }
}

function withTool(items: ActivityItem[], event: RunEvent, state: ToolState): ActivityItem[] {
  const id = `tool:${event.toolCallId}`
  const index = items.findIndex((item) => item.id === id)
  const tool: ToolItem = { kind: 'tool', id, callId: event.toolCallId!, name: event.toolName ?? 'Tool', state, at: items[index]?.at ?? event.timestamp, ...(state === 'running' ? {} : { endedAt: event.timestamp }) }
  return index === -1 ? [...items, tool] : items.map((item, at) => (at === index ? tool : item))
}

function applyType(items: ActivityItem[], event: RunEvent, id: string): ActivityItem[] {
  switch (event.type) {
    case RunEventType.session_ready:
      return [...items, { kind: 'marker', id, at: event.timestamp, text: event.mode === RunEventMode.resumed ? 'Sandbox ready, resumed from the checkpoint' : 'Sandbox ready', tone: 'muted' }]
    case RunEventType.execution_started:
      return [...items, { kind: 'marker', id, at: event.timestamp, text: `The agent started${event.runAttempt > 1 ? `, attempt ${event.runAttempt}` : ''}`, tone: 'muted' }]
    case RunEventType.assistant_reasoning:
    case RunEventType.assistant_message:
      // A step that said nothing (the model went straight to a tool) has no line.
      if (!event.text?.trim()) return items
      return [
        ...items,
        {
          kind: 'text',
          id,
          at: event.timestamp,
          voice: event.type === RunEventType.assistant_reasoning ? 'reasoning' : 'message',
          text: event.text ?? '',
          truncated: event.truncated ?? false,
        },
      ]
    case RunEventType.tool_started:
      return withTool(items, event, 'running')
    case RunEventType.tool_completed:
      return withTool(items, event, event.status === RunEventStatus.failed ? 'failed' : 'succeeded')
    case RunEventType.execution_finished:
      return [...items, finishedMarker(event, id)]
    default:
      return items
  }
}

/**
 * Folds one live activity record into what the run shows. Applying a frame
 * already applied returns the same state, so a reconnect that replays from an
 * older cursor changes nothing. A frame without an id is keyed by its
 * sequence.
 */
export function applyRunEvent(state: ActivityState, event: RunEvent, frameId?: string): ActivityState {
  const key = frameId ?? `${event.runAttempt}:${event.sequence}`
  if (state.seen.has(key)) return state
  return {
    items: applyType(state.items, event, key),
    cursor: frameId ?? state.cursor,
    seen: new Set(state.seen).add(key),
  }
}
