import { useState, type ReactNode } from 'react'
import { DataListRow, DetailList } from '@/components/branded'

/** A list row that opens in place: the facts behind it on the left, what can
 *  be done with it on the right. */
export function ExpandableRow({ columns, label, children, facts, actions }: { columns: string; label: string; children: ReactNode; facts: ReactNode; actions: ReactNode }) {
  const [open, setOpen] = useState(false)
  return (
    <div className="border-t border-border-subtle first:border-t-0">
      <DataListRow columns={columns} label={label} expanded={open} onActivate={() => setOpen(!open)}>
        {children}
      </DataListRow>
      {open && (
        <div className="mb-4 flex flex-wrap items-start justify-between gap-5 rounded-[10px] bg-[var(--well)] p-4.5">
          <div className="min-w-0 flex-[1_1_380px]">
            <DetailList>{facts}</DetailList>
          </div>
          <div className="flex flex-wrap gap-2">{actions}</div>
        </div>
      )}
    </div>
  )
}
