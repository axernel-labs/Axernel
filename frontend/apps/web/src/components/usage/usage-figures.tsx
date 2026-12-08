import { cn } from '@/lib/utils'

export type UsageFigure = {
  label: string
  value: number | string
  /** The exact value, when `value` is a shortened one. */
  title?: string
  /** What the figure is made of or how far to trust it. */
  note: string
}

/** A row of headline figures, each over what it is made of. The caller sets the columns. */
export function UsageFigures({ figures, className }: { figures: UsageFigure[]; className?: string }) {
  return (
    <dl className={cn('grid gap-x-8 gap-y-6', className)}>
      {figures.map((figure) => (
        <div key={figure.label} className="flex min-w-0 flex-col gap-1">
          <dt className="text-meta text-fg-muted">{figure.label}</dt>
          <dd className="text-head font-medium tabular-nums text-foreground" title={figure.title}>
            {typeof figure.value === 'number' ? figure.value.toLocaleString('en-US') : figure.value}
          </dd>
          <dd className="text-meta tabular-nums text-fg-muted text-balance">{figure.note}</dd>
        </div>
      ))}
    </dl>
  )
}
