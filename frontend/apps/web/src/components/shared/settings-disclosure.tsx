import { useState, type ReactNode } from 'react'
import { ChevronDown } from 'lucide-react'
import { cn } from '@/lib/utils'

/** Settings most people never touch: one line saying what they hold, and the
 *  fields under it. `needed` opens it when something in it wants an
 *  answer, and it stays open after. */
export function SettingsDisclosure({ label, summary, needed = false, children }: { label: string; summary: string; needed?: boolean; children: ReactNode }) {
  const [opened, setOpened] = useState(false)
  if (needed && !opened) setOpened(true)
  return (
    <div className="flex flex-col gap-5">
      <button
        type="button"
        aria-label={label}
        aria-expanded={opened}
        onClick={() => setOpened(!opened)}
        className="focus-ring-edge flex min-h-9 w-full items-center gap-2.5 rounded-md border border-border px-3 text-left text-body hover:bg-[var(--wash-hover)]"
      >
        <span className="min-w-0 flex-1 truncate text-fg-muted">{summary}</span>
        <span className="font-medium">{opened ? 'Hide' : 'Change'}</span>
        <ChevronDown aria-hidden className={cn('size-4 text-fg-muted transition-transform', opened && 'rotate-180')} />
      </button>
      {opened && children}
    </div>
  )
}
