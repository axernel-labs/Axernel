import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'

/**
 * A page's title and what you can do from it, at the top of the page itself:
 * the sheet has no header band. `back` names the list this page was opened
 * from.
 */
export function PageHeader({
  eyebrow,
  title,
  subtitle,
  back,
  identity,
  actions,
}: {
  /** What kind of thing the title names, said above it. */
  eyebrow?: string
  title: ReactNode
  subtitle?: ReactNode
  back?: { to: string; label: string }
  /** A fact about the thing the title names, such as its status. */
  identity?: ReactNode
  actions?: ReactNode
}) {
  return (
    <header className="mb-7">
      {back && (
        <Link to={back.to} className="focus-ring-edge mb-2 inline-flex rounded-sm text-body font-medium text-fg-muted underline underline-offset-4 hover:text-foreground">
          {back.label}
        </Link>
      )}
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="min-w-0 max-w-full flex-[1_1_320px]">
          {eyebrow && <p className="mb-1 text-meta font-medium text-fg-muted">{eyebrow}</p>}
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="min-w-0 text-page font-semibold [overflow-wrap:anywhere]">{title}</h1>
            {identity}
          </div>
          {subtitle && <p className="mt-1.5 max-w-[760px] text-body text-fg-muted">{subtitle}</p>}
        </div>
        {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
      </div>
    </header>
  )
}
