import type { ReactNode } from 'react'
import { useFollowLatest } from '@/hooks/use-follow-latest'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/** The main column's gutters: 860 of content, centred in whatever is left. */
const GUTTER = 'px-[max(28px,calc((100%-860px)/2))]'

/**
 * A screen that fills the sheet: the thing being worked on, and a panel beside
 * it that answers. Each side scrolls by itself, so the panel stays put.
 */
export function SplitScreen({
  title,
  subtitle,
  actions,
  children,
  footer,
  aside,
  asideHeader,
  asideLabel,
  asideLatest,
}: {
  title: ReactNode
  subtitle?: ReactNode
  actions: ReactNode
  children: ReactNode
  /** Kept in view under the main column. */
  footer?: ReactNode
  aside: ReactNode
  /** Kept in view over the panel. */
  asideHeader?: ReactNode
  asideLabel: string
  /** The id of what is growing in the panel, while it grows: the panel opens
   *  at its end and follows it. */
  asideLatest?: string
}) {
  const { scrollerRef, contentRef, away, toLatest, onScroll } = useFollowLatest(asideLatest)
  return (
    <div className="grid h-full min-h-0 grid-cols-[minmax(0,1fr)_clamp(340px,32vw,640px)]">
      <div className="flex min-h-0 min-w-0 flex-col">
        <header className={cn('flex flex-none flex-wrap items-center gap-3 border-b border-border-subtle py-3.5', GUTTER)}>
          <div className="min-w-0 flex-[1_1_220px]">
            <h1 className="truncate text-[18px] font-semibold leading-6">{title}</h1>
            {subtitle && <div className="text-meta text-fg-muted">{subtitle}</div>}
          </div>
          <div className="flex flex-wrap items-center gap-2">{actions}</div>
        </header>
        <div className={cn('min-h-0 flex-1 overflow-auto pb-16', GUTTER)}>{children}</div>
        {footer && <div className={cn('max-h-[55%] flex-none overflow-auto border-t border-border-subtle py-4', GUTTER)}>{footer}</div>}
      </div>
      <aside aria-label={asideLabel} className="relative flex min-h-0 min-w-0 flex-col border-l border-border-subtle bg-background">
        {asideHeader && <div className="flex-none border-b border-border-subtle px-5 py-3">{asideHeader}</div>}
        <div ref={scrollerRef} onScroll={onScroll} className="min-h-0 flex-1 overflow-auto p-5">
          <div ref={contentRef}>{aside}</div>
        </div>
        {away && (
          <Button type="button" variant="outline" size="sm" onClick={toLatest} className="absolute bottom-3 left-1/2 -translate-x-1/2 bg-card shadow-sm">
            Jump to latest
          </Button>
        )}
      </aside>
    </div>
  )
}

/** A group of a long form: what it is for on the left, its fields on the right. */
export function SplitSection({ title, hint, children }: { title: string; hint?: string; children: ReactNode }) {
  return (
    <section className="flex flex-wrap gap-x-9 gap-y-3.5 border-t border-border-subtle py-6.5 first:border-t-0">
      <div className="flex-[1_1_150px]">
        <h2 className="text-body font-semibold">{title}</h2>
        {hint && <p className="mt-0.5 text-meta text-fg-muted">{hint}</p>}
      </div>
      <div className="flex min-w-0 flex-[3_1_440px] flex-col gap-4">{children}</div>
    </section>
  )
}
