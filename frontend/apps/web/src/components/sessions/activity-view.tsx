import { Wrench } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import type { ActivityItem, ToolState } from '@/calc/run-activity'
import { cn } from '@/lib/utils'

const BOTTOM_THRESHOLD_PX = 24

const TOOL_STATE: Record<ToolState, { word: string; tone: string }> = {
  running: { word: 'Running', tone: 'text-foreground' },
  succeeded: { word: 'Succeeded', tone: 'text-success' },
  failed: { word: 'Failed', tone: 'text-danger' },
}

function Item({ item }: { item: ActivityItem }) {
  if (item.kind === 'marker') {
    return <p className={cn('text-meta', item.tone === 'danger' ? 'text-danger' : 'text-fg-muted')}>{item.text}</p>
  }
  if (item.kind === 'tool') {
    const state = TOOL_STATE[item.state]
    return (
      <div className="flex w-full items-center gap-2 font-mono text-meta">
        <Wrench aria-hidden="true" className="h-3.5 w-3.5 flex-none text-fg-muted" />
        <span className="min-w-0 truncate font-medium text-foreground">{item.name}</span>
        <span className={cn('ml-auto flex-none font-sans font-medium', state.tone)}>{state.word}</span>
      </div>
    )
  }
  return (
    <p className={cn('whitespace-pre-wrap', item.voice === 'reasoning' ? 'text-meta italic text-fg-muted' : 'text-body text-foreground')}>
      {item.text}
      {item.truncated && <span className="not-italic text-fg-muted"> (cut short)</span>}
    </p>
  )
}

/**
 * The live activity feed: reasoning in a quieter voice, messages as prose,
 * one line per tool call, and the sandbox and agent milestones. Follows new
 * items while the reader is at the bottom; otherwise offers "New activity"
 * instead of pulling the view down.
 */
export function ActivityView({ items, terminal = false }: { items: ActivityItem[]; terminal?: boolean }) {
  const scrollRef = useRef<HTMLDivElement>(null)
  const atBottomRef = useRef(true)
  const [showNew, setShowNew] = useState(false)

  useEffect(() => {
    const el = scrollRef.current
    if (!el) return
    if (atBottomRef.current) el.scrollTop = el.scrollHeight
    else setShowNew(true)
  }, [items.length])

  function onScroll() {
    const el = scrollRef.current!
    atBottomRef.current = el.scrollHeight - el.scrollTop - el.clientHeight <= BOTTOM_THRESHOLD_PX
    if (atBottomRef.current) setShowNew(false)
  }

  function scrollToBottom() {
    const el = scrollRef.current!
    el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' })
    atBottomRef.current = true
    setShowNew(false)
  }

  if (items.length === 0) {
    return <p className="text-meta text-fg-muted">{terminal ? 'No activity was recorded.' : 'No activity yet.'}</p>
  }

  return (
    <div className="relative">
      <div ref={scrollRef} onScroll={onScroll} className="flex max-h-[480px] flex-col gap-3 overflow-y-auto" role="log" aria-label="Live activity">
        {items.map((item) => (
          <Item key={item.id} item={item} />
        ))}
      </div>
      {showNew && (
        <button
          type="button"
          onClick={scrollToBottom}
          className="absolute bottom-3 left-1/2 -translate-x-1/2 rounded-full bg-foreground px-3 py-1.5 text-meta font-medium text-background shadow-[var(--edge-hairline),var(--shadow-lg)]"
        >
          New activity
        </button>
      )}
    </div>
  )
}
