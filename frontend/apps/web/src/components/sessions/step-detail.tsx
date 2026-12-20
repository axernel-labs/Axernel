import type { ReactNode } from 'react'
import { AuditRecordType } from '@/api/contract'
import type { ActivityItem, ToolItem } from '@/calc/run-activity'
import { readableToolInput, readableToolOutput } from '@/calc/tool-text'
import type { useRunAudit } from '@/hooks/use-run-audit'

type RunAudit = ReturnType<typeof useRunAudit>

function Well({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <h4 className="mb-1 text-meta font-medium text-fg-muted">{label}</h4>
      <pre className="max-h-[320px] overflow-auto whitespace-pre-wrap rounded-md border border-border-subtle bg-card p-3 font-mono text-meta [overflow-wrap:anywhere]">{children}</pre>
    </div>
  )
}

/** One step in full: a tool's input and result, or the whole of what was said. */
export function StepDetail({ item, audit }: { item: ActivityItem; audit: RunAudit }) {
  if (item.kind === 'tool') return <ToolCall tool={item} audit={audit} />
  return (
    <p className="whitespace-pre-wrap text-body leading-relaxed [overflow-wrap:anywhere]">
      {item.text}
      {item.kind === 'text' && item.truncated && <span className="text-fg-muted"> (cut short)</span>}
    </p>
  )
}

/** Read from the run's audit stream, which goes with the sandbox. */
function ToolCall({ tool, audit }: { tool: ToolItem; audit: RunAudit }) {
  const records = audit.records.filter(({ toolCallId }) => toolCallId === tool.callId)
  const said = (type: AuditRecordType) => records.find((record) => record.type === type)?.payload.text
  const input = said(AuditRecordType.tool_input)
  const output = said(AuditRecordType.tool_output)
  if (records.length === 0) {
    return (
      <p className="text-meta text-fg-muted">
        {audit.status === 'unavailable' ? `The input and result are not available. ${audit.message}` : audit.status === 'ended' ? 'Nothing was recorded for this call.' : 'Reading the input and result.'}
      </p>
    )
  }
  return (
    <div className="flex flex-col gap-3">
      {input !== undefined && <Well label="Input">{readableToolInput(input)}</Well>}
      {output !== undefined && <Well label="Result">{readableToolOutput(output)}</Well>}
    </div>
  )
}
