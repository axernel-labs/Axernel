import { useState } from 'react'
import { AuditRecordType } from '@/api/contract'
import type { Run } from '@/api/runs'
import type { ActivityItem } from '@/calc/run-activity'
import { formatDuration } from '@/calc/format-duration'
import { isTerminalPhase } from '@/calc/run-phase'
import { runSteps, type RunStep } from '@/calc/run-steps'
import { SegmentedControl } from '@/components/ui/segmented-control'
import { useRunAudit } from '@/hooks/use-run-audit'
import { cn } from '@/lib/utils'
import { StepDetail } from './step-detail'

type Filter = 'all' | 'tools' | 'failed'

const SHOWS: Record<Filter, (step: RunStep) => boolean> = {
  all: () => true,
  tools: ({ item }) => item.kind === 'tool',
  failed: ({ failed }) => failed,
}

function face({ item, failed }: RunStep): string {
  if (failed) return 'bg-danger'
  return item.kind === 'tool' ? 'bg-info' : 'bg-fg-ghost'
}

/** What the agent said reads as itself; a tool as its name and what it was given. */
function StepLine({ step }: { step: RunStep }) {
  const { item } = step
  if (item.kind === 'text') return <span className={cn('truncate text-body', item.voice === 'reasoning' && 'text-fg-muted')}>{item.text}</span>
  return (
    <span className={cn('truncate text-body', item.kind === 'marker' && !step.failed && 'text-fg-muted')}>
      <span className={cn(item.kind === 'tool' && 'font-medium')}>{step.title}</span>
      {step.detail && <span className={cn('ml-2 text-meta', step.failed ? 'text-danger' : 'text-fg-muted')}>{step.detail}</span>}
      {step.about && <span className="ml-2 font-mono text-meta text-fg-muted">{step.about}</span>}
    </span>
  )
}

/**
 * What the run did, a line a step, each opening in place. With `overview` the
 * steps are also drawn as one bar, as wide as each took, over a filter; both
 * stay in view while the steps scroll under them.
 */
export function RunSteps({ run, items, overview = false }: { run: Run; items: ActivityItem[]; overview?: boolean }) {
  const audit = useRunAudit(run.sessionId, run.id, items.some((item) => item.kind === 'tool'))
  const [filter, setFilter] = useState<Filter>('all')
  const [openId, setOpenId] = useState<string | null>(null)
  const live = !isTerminalPhase(run.status.phase)
  const inputs = new Map(audit.records.filter(({ type }) => type === AuditRecordType.tool_input).map(({ toolCallId, payload }) => [toolCallId, payload.text]))
  const steps = runSteps(items, inputs, live)
  const failures = steps.filter(SHOWS.failed).length

  if (steps.length === 0) return <p className="text-meta text-fg-muted">{live ? 'No activity yet.' : 'No activity was recorded.'}</p>

  function openFromBar(id: string) {
    setFilter('all')
    setOpenId(id)
    requestAnimationFrame(() => document.getElementById(`step-${id}`)?.scrollIntoView({ block: 'start' }))
  }

  return (
    <div>
      {overview && (
        <div className="sticky -top-5 z-10 -mx-5 -mt-5 mb-2 flex flex-col gap-3 bg-background px-5 pb-2 pt-5">
          <div role="group" aria-label="Run timeline" className="flex h-4 gap-0.5">
            {steps.map((step) => (
              <button
                key={step.item.id}
                type="button"
                onClick={() => openFromBar(step.item.id)}
                aria-label={`${step.title}${step.seconds === null ? '' : `, ${formatDuration(step.seconds)}`}`}
                title={step.title}
                style={{ flex: `${Math.max(step.seconds ?? 0, 0.5)} 1 0` }}
                className={cn('focus-ring-edge min-w-0.5 rounded-[3px]', face(step), openId === step.item.id && 'outline-2 outline-offset-1 outline-foreground')}
              />
            ))}
          </div>
          <SegmentedControl
            size="sm"
            aria-label="Steps to show"
            className="self-start"
            options={[
              { value: 'all', label: 'All' },
              { value: 'tools', label: 'Tools' },
              ...(failures > 0 ? [{ value: 'failed' as const, label: `Failed ${failures}` }] : []),
            ]}
            value={filter}
            onValueChange={setFilter}
          />
        </div>
      )}
      <ol role="log" aria-label="Steps" className="-mx-2 flex flex-col gap-0.5">
        {steps.filter(SHOWS[filter]).map((step) => {
          const open = openId === step.item.id
          return (
            <li key={step.item.id} id={`step-${step.item.id}`} className="scroll-mt-24">
              <button
                type="button"
                aria-expanded={open}
                onClick={() => setOpenId(open ? null : step.item.id)}
                className={cn('focus-ring-edge grid min-h-8 w-full grid-cols-[8px_minmax(0,1fr)_auto] items-center gap-2.5 rounded-md px-2 py-1 text-left hover:bg-[var(--wash-hover)]', open && 'bg-[var(--wash-selected)]')}
              >
                <span aria-hidden className={cn('size-2 rounded-full', face(step))} />
                <StepLine step={step} />
                <span className="font-mono text-meta text-fg-muted">{step.seconds !== null && formatDuration(step.seconds)}</span>
              </button>
              {open && (
                <div className="pb-4 pl-[26px] pr-2 pt-2">
                  <StepDetail item={step.item} audit={audit} />
                </div>
              )}
            </li>
          )
        })}
      </ol>
      {live && <p className="animate-pulse py-1.5 text-meta text-fg-muted motion-reduce:animate-none">Working…</p>}
    </div>
  )
}
