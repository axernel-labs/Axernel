import { useRef, useState } from 'react'
import { Maximize2 } from 'lucide-react'
import { cn } from '@/lib/utils'
import { parseJsonErrorLine } from '@/calc/json-tokens'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { JsonHighlight } from '@/components/ui/json-highlight'
import { Textarea } from '@/components/ui/textarea'

/**
 * The highlighted read of the same text the textarea holds underneath it. It
 * has to reproduce the textarea's own font, size and whitespace wrapping
 * exactly, or the two layers drift apart under the caret. Each line is a block
 * of its own, so a line that wraps keeps one number, hung in the gutter beside
 * its first row. `errorLines` get a wavy underline, so the strip's message has
 * a spot to point at.
 */
function HighlightedText({ value, errorLines }: { value: string; errorLines: number[] }) {
  return (
    <>
      {value.split('\n').map((line, index) => (
        <span key={index} className="relative block">
          <span className="absolute right-full mr-3 w-8 select-none text-right text-fg-muted">{index + 1}</span>
          <span className={errorLines.includes(index + 1) ? 'underline decoration-wavy decoration-danger underline-offset-4' : undefined}>
            {/* An empty block has no height; the zero-width space gives a blank line its row. */}
            {line === '' ? '\u200b' : <JsonHighlight value={line} />}
          </span>
        </span>
      ))}
    </>
  )
}

/** A JSON well, 360 high at least unless `className` says otherwise, with its parse strip along the bottom
 *  edge naming either the parse error or the text's size. Expand opens the
 *  same text in a dialog with room for a long schema; both edit one value. */
export function JsonEditor(props: WellProps) {
  const [expanded, setExpanded] = useState(false)
  return (
    <>
      <JsonWell {...props} onExpand={() => setExpanded(true)} />
      <Dialog open={expanded} onOpenChange={setExpanded}>
        <DialogContent size="work" className="sm:max-w-[1100px]">
          <DialogHeader>
            <DialogTitle>{props.label}</DialogTitle>
            <DialogDescription className="sr-only">Changes also appear in the main form.</DialogDescription>
          </DialogHeader>
          <JsonWell {...props} className="min-h-[70vh]" />
        </DialogContent>
      </Dialog>
    </>
  )
}

type WellProps = {
  /** Sizes the well on the page; the dialog has its own size. */
  className?: string
  value: string
  onChange: (text: string) => void
  error?: string
  /** Where `error` sits, when the caller knows: a problem with what the text
   *  says rather than with its syntax. A syntax error names its own line. */
  errorLines?: number[]
  disabled?: boolean
  /** `aria-label` on the well; two wells on one screen need names of their
   *  own, or a screen reader hears the same label twice. */
  label: string
}

function JsonWell({
  value,
  onChange,
  error,
  errorLines,
  disabled,
  label,
  onExpand,
  className,
}: WellProps & { onExpand?: () => void }) {
  const preRef = useRef<HTMLPreElement>(null)
  const bytes = new TextEncoder().encode(value).length
  const invalid = Boolean(error)
  const syntaxLine = error ? parseJsonErrorLine(error) : null
  const marked = errorLines?.length ? errorLines : syntaxLine === null ? [] : [syntaxLine]

  return (
    <div
      className={cn(
        'flex min-h-[360px] flex-col rounded-md bg-[var(--well)]',
        invalid && '[outline-width:1px] [outline-style:solid] [outline-color:var(--danger)]',
        className,
      )}
    >
      <div className="relative flex-1">
        {/* Same font, size, padding and wrapping as the textarea above it,
            so the caret in the transparent text lands on the colored glyph
            underneath rather than beside it. */}
        <pre
          ref={preRef}
          aria-hidden
          className="pointer-events-none absolute inset-0 overflow-hidden whitespace-pre-wrap break-words py-3 pl-12 pr-3.5 font-mono text-meta leading-relaxed"
        >
          <HighlightedText value={value} errorLines={marked} />
        </pre>
        <Textarea
          variant="well"
          aria-label={label}
          aria-invalid={invalid}
          value={value}
          disabled={disabled}
          onChange={(event) => onChange(event.target.value)}
          onScroll={(event) => {
            if (preRef.current) {
              preRef.current.scrollTop = event.currentTarget.scrollTop
              preRef.current.scrollLeft = event.currentTarget.scrollLeft
            }
          }}
          spellCheck={false}
          className="absolute inset-0 h-full resize-none bg-transparent pl-12 text-transparent caret-foreground"
        />
      </div>
      <div className="flex items-center justify-between gap-2 border-t border-border-subtle px-3.5 py-2 text-label">
        <span className={error ? 'text-danger' : 'text-fg-muted'}>
          {error ? stripMessage(error, errorLines?.[0], syntaxLine) : 'Valid JSON'}
        </span>
        <span className="flex items-center gap-2 text-fg-muted">
          {`${bytes.toLocaleString()} bytes`}
          {onExpand && (
            <button type="button" aria-label={`Expand ${label}`} onClick={onExpand} className="focus-ring-edge rounded-sm p-0.5 hover:text-foreground">
              <Maximize2 className="size-3.5" aria-hidden />
            </button>
          )}
        </span>
      </div>
    </div>
  )
}

function stripMessage(error: string, problemLine: number | undefined, syntaxLine: number | null): string {
  if (problemLine !== undefined) return `Line ${problemLine}: ${error}`
  return syntaxLine === null ? error : `Line ${syntaxLine}: syntax error`
}
