import { Link } from 'react-router-dom'
import { cn } from '@/lib/utils'

export type SetupItem = { title: string; value: string; detail: string; to: string; tone?: 'warn' }

/** What an agent can be built from here, and the way to each. */
export function SetupStrip({ items }: { items: SetupItem[] }) {
  return (
    <section aria-label="Project setup" className="grid auto-cols-fr grid-flow-col divide-x divide-border-subtle overflow-hidden rounded-lg border border-border">
      {items.map(({ title, value, detail, to, tone }) => (
        <Link key={title} to={to} className="focus-ring-inset min-w-0 px-4.5 py-4 transition-colors hover:bg-[var(--wash-hover)]">
          <span className="block text-meta text-fg-muted">{title}</span>
          <span className="my-0.5 block truncate text-name font-semibold text-foreground" title={value}>
            {value}
          </span>
          <span className={cn('block truncate text-meta', tone === 'warn' ? 'text-warn' : 'text-fg-muted')} title={detail}>
            {detail}
          </span>
        </Link>
      ))}
    </section>
  )
}
