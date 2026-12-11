import { useLayoutEffect, useRef, useState, type ReactNode } from 'react'
import { Check, Copy, Maximize2 } from 'lucide-react'
import { EyebrowLabel } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { JsonHighlight } from '@/components/ui/json-highlight'
import { copyText } from '@/lib/clipboard'
import { cn } from '@/lib/utils'

const COPIED_TIMEOUT_MS = 1_500

/**
 * A block of machine text in a grey well, held to a fixed height. Copy and
 * Expand sit inside the well, top right: both act on the text, so both sit on
 * it, and the heading row is left to the label and, for a well that is one of
 * two views of the same thing, the control that switches between them.
 *
 * The well is bounded, not clamped: it scrolls, so the whole text is reachable
 * without leaving the page. Expand is for reading it against room rather than
 * for reaching the end of it, and opens the same dialog `JsonEditor` and the
 * agent's Instructions field open, so the app has one expand.
 */
export function TextWell({
  label,
  labelHidden,
  text,
  json,
  actions,
  unclamped,
}: {
  label: string
  /** Under a heading that already names it, the label is kept for the buttons
   *  and screen readers and not drawn a second time. */
  labelHidden?: boolean
  text: string
  /** Instructions is prose; the two schema wells are JSON, colored the same
   *  way the editable `JsonEditor` colors it (`components/ui/json-highlight`). */
  json?: boolean
  /** Tools of the section, on its heading row. */
  actions?: ReactNode
  /** Under a fold the reader has already opened, the whole text shows. */
  unclamped?: boolean
}) {
  const [expanded, setExpanded] = useState(false)
  const [overflowing, setOverflowing] = useState(false)
  const [copied, setCopied] = useState(false)
  const well = useRef<HTMLPreElement>(null)

  // ponytail: measured when the text changes, not on resize; the wells that
  // use this sit in fixed-width columns. ResizeObserver if one ever does not.
  useLayoutEffect(() => {
    const el = well.current!
    setOverflowing(el.scrollHeight > el.clientHeight + 1)
  }, [text])

  async function onCopy() {
    await copyText(text)
    setCopied(true)
    window.setTimeout(() => setCopied(false), COPIED_TIMEOUT_MS)
  }

  const body = json ? <JsonHighlight value={text} /> : text

  return (
    // Named, so the well is a landmark a screen reader can jump to and not an
    // anonymous run of machine text. `labelHidden` hides the drawn label, never
    // the name.
    <section aria-label={label} className="flex flex-col gap-2">
      <div className={cn('flex items-center justify-between gap-3', actions && 'min-h-8', labelHidden && (actions ? 'justify-end' : 'sr-only'))}>
        <EyebrowLabel tone="muted" className={cn(labelHidden && 'sr-only')}>
          {label}
        </EyebrowLabel>
        {actions}
      </div>
      <div className="relative">
        <pre
          ref={well}
          className={cn(
            // `pr-20` keeps the first lines clear of the two buttons.
            'overflow-x-auto whitespace-pre-wrap rounded-md bg-[var(--well)] py-3 pl-3.5 pr-20 font-mono text-meta leading-relaxed text-foreground',
            // 336px is 16 lines of 12px/1.625 type plus the well's own padding.
            !unclamped && 'max-h-[336px] overflow-y-auto',
          )}
        >
          {body}
        </pre>
        <div className="absolute right-1.5 top-1.5 flex items-center gap-0.5">
          {overflowing && (
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-haspopup="dialog"
              aria-label={`Expand ${label}`}
              title="Expand"
              onClick={() => setExpanded(true)}
            >
              <Maximize2 />
            </Button>
          )}
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            aria-label={`Copy ${label}`}
            title={copied ? 'Copied' : 'Copy'}
            onClick={() => void onCopy()}
          >
            {copied ? <Check /> : <Copy />}
          </Button>
        </div>
      </div>

      <Dialog open={expanded} onOpenChange={setExpanded}>
        <DialogContent size="work" className="sm:max-w-[1100px]">
          <DialogHeader>
            <DialogTitle>{label}</DialogTitle>
            <DialogDescription className="sr-only">The same text, with more room.</DialogDescription>
          </DialogHeader>
          <pre className="max-h-[70vh] overflow-auto whitespace-pre-wrap rounded-md bg-[var(--well)] p-3.5 font-mono text-meta leading-relaxed text-foreground">
            {body}
          </pre>
        </DialogContent>
      </Dialog>
    </section>
  )
}
