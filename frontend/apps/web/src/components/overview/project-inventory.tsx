import { Link } from 'react-router-dom'
import type { RoutePath } from '@/lib/routes'

export type InventoryItem = { label: string; count: number; to: RoutePath }

/** What the project holds, as a quiet way in to each list. Never the headline. */
export function ProjectInventory({ items }: { items: InventoryItem[] }) {
  return (
    <section className="flex flex-col gap-2">
      <p className="text-column text-fg-muted">In this project</p>
      <ul className="flex flex-wrap gap-x-6 gap-y-2">
        {items.map((item) => (
          <li key={item.label}>
            <Link to={item.to} className="group flex items-baseline gap-1.5 rounded-md text-meta focus-ring-edge">
              <span className="text-body font-medium tabular-nums text-foreground">{item.count.toLocaleString('en-US')}</span>
              <span className="text-fg-muted underline decoration-transparent underline-offset-4 group-hover:decoration-border-strong">{item.label}</span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
