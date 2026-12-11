import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { Card } from '@/components/ui/card'
import type { RoutePath } from '@/lib/routes'

/** A block of the dashboard: what it shows, what that covers, and the list behind it when there is one. */
export function OverviewCard({ title, sub, link, children }: { title: string; sub: string; link?: { label: string; to: RoutePath }; children: ReactNode }) {
  return (
    <Card className="h-full min-w-0 gap-4 p-5">
      <div className="flex items-start justify-between gap-4">
        <div className="flex min-w-0 flex-col">
          <h2 className="text-name font-medium text-foreground">{title}</h2>
          <span className="text-meta text-fg-muted">{sub}</span>
        </div>
        {link && (
          <Link to={link.to} className="shrink-0 text-meta text-fg-2 underline decoration-border-strong underline-offset-4 hover:text-foreground">
            {link.label}
          </Link>
        )}
      </div>
      {children}
    </Card>
  )
}
