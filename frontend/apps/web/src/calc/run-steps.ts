import type { ActivityItem } from './run-activity'
import { secondsBetween } from './run-phase'
import { toolInputSummary } from './tool-text'

export type RunStep = {
  item: ActivityItem
  title: string
  detail: string
  /** What a tool was called with, in one line. */
  about: string
  failed: boolean
  seconds: number | null
}

/** A tool's own name, without the server and gateway names put before it. */
function toolTitle(name: string): string {
  return name.replace(/^(mcp__[^_]+__|axernel_|submission_)/, '').replace(/^axernel_(mcp|oauth)_[0-9a-f]+[-_]/, '')
}

function words(item: ActivityItem, live: boolean): Pick<RunStep, 'title' | 'detail' | 'failed'> {
  switch (item.kind) {
    case 'tool':
      return { title: toolTitle(item.name), detail: { running: live ? 'Running' : 'Stopped', succeeded: '', failed: 'Failed' }[item.state], failed: item.state === 'failed' }
    case 'text':
      return { title: item.voice === 'reasoning' ? 'Thinking' : 'Message', detail: item.text, failed: false }
    case 'marker':
      return { title: item.text, detail: '', failed: item.tone === 'danger' }
  }
}

/** The run's activity with how long each step took. A tool says when it began
 *  and ended; anything else took the time since the step before it. `inputs`
 *  holds what each tool call was given, by call id, once that has been read.
 *  A tool with no end in a run that is over was stopped with it. */
export function runSteps(items: ActivityItem[], inputs: ReadonlyMap<string, string> = new Map(), live = true): RunStep[] {
  let before: string | undefined
  return items.map((item) => {
    const [from, to] = item.kind === 'tool' ? [item.at, item.endedAt] : [before, item.at]
    before = to ?? item.at
    const about = item.kind === 'tool' ? toolInputSummary(inputs.get(item.callId) ?? '') : ''
    return { item, ...words(item, live), about, seconds: secondsBetween(from, to) }
  })
}
