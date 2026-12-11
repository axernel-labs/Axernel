import { ChevronRight } from 'lucide-react'
import { useState } from 'react'
import { clockTime } from '@/calc/clock-time'
import { EyebrowLabel } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { JsonHighlight } from '@/components/ui/json-highlight'
import { toast } from '@/components/ui/use-toast'
import { copyText } from '@/lib/clipboard'
import { cn } from '@/lib/utils'

type Record = { type: string; timestamp: string; sequence: number; toolName?: string }

function RecordRow({ record }: { record: Record }) {
  const [open, setOpen] = useState(false)
  return (
    <li>
      <button
        type="button"
        aria-expanded={open}
        onClick={() => setOpen((current) => !current)}
        className="flex h-8 w-full items-center gap-2 rounded-md px-2 text-left font-mono text-meta hover:bg-[var(--well)]"
      >
        <ChevronRight aria-hidden="true" className={cn('h-3.5 w-3.5 flex-none text-fg-muted transition-transform duration-150', open && 'rotate-90')} />
        <span className="w-6 flex-none text-right text-fg-muted">{record.sequence}</span>
        <span className="flex-none text-foreground">{record.type}</span>
        <span className="min-w-0 flex-1 truncate text-fg-muted">{record.toolName ?? ''}</span>
        <span className="flex-none text-fg-muted">{clockTime(record.timestamp)}</span>
      </button>
      {open && (
        <pre className="mb-1 ml-[22px] mr-2 overflow-x-auto whitespace-pre-wrap rounded-md bg-[var(--well)] px-3.5 py-3 font-mono text-meta leading-relaxed text-foreground">
          <JsonHighlight value={JSON.stringify(record, null, 2)} />
        </pre>
      )}
    </li>
  )
}

/**
 * A run stream's records as they arrived, for diagnosis: one line each
 * (sequence, type, tool, time) that opens into the whole record, so a long
 * run reads as a list to scan. Copy takes them all. Serves both streams: the
 * live activity events and the audit records.
 */
export function RawRecordList({ label, records, empty }: { label: string; records: Record[]; empty: string }) {
  async function onCopy() {
    await copyText(JSON.stringify(records, null, 2))
    toast({ title: `${label} copied`, variant: 'success' })
  }

  return (
    <section className="flex flex-col gap-2">
      <div className="flex min-h-8 items-center justify-between gap-2">
        <EyebrowLabel tone="muted">{`${label} (${records.length})`}</EyebrowLabel>
        {records.length > 0 && (
          <Button type="button" variant="ghost" size="sm" aria-label={`Copy ${label.toLowerCase()}`} onClick={() => void onCopy()}>
            Copy all
          </Button>
        )}
      </div>
      {records.length === 0 ? (
        <p className="text-meta text-fg-muted">{empty}</p>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {records.map((record, index) => (
            <RecordRow key={index} record={record} />
          ))}
        </ul>
      )}
    </section>
  )
}
