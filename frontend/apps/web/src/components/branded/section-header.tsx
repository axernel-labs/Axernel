import type { ReactNode } from 'react'

/** A section's name inside a page, what it holds, and what you can do to it. */
export function SectionHeader({ id, title, hint, actions }: { id?: string; title: string; hint?: ReactNode; actions?: ReactNode }) {
  return (
    <div className="mb-3 flex flex-wrap items-end justify-between gap-3">
      <div className="min-w-0 flex-[1_1_320px]">
        <h2 id={id} className="text-title font-semibold text-foreground">
          {title}
        </h2>
        {hint && <p className="mt-0.5 text-meta text-fg-muted">{hint}</p>}
      </div>
      {actions && <div className="flex items-center gap-2">{actions}</div>}
    </div>
  )
}
