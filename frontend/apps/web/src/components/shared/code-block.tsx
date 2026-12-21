import { useState } from 'react'
import { Check, Copy } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { copyText } from '@/lib/clipboard'

const COPIED_TIMEOUT_MS = 1_500

/** Code to take away: the whole of it, under a bar with Copy. */
export function CodeBlock({ code, label }: { code: string; label: string }) {
  const [copied, setCopied] = useState(false)

  async function onCopy() {
    await copyText(code)
    setCopied(true)
    window.setTimeout(() => setCopied(false), COPIED_TIMEOUT_MS)
  }

  return (
    <section aria-label={label} className="min-w-0 rounded-lg border border-border-subtle bg-[var(--well)]">
      <div className="flex items-center justify-between gap-3 border-b border-border-subtle py-1.5 pl-4 pr-2">
        <span className="truncate text-meta text-fg-muted">{label}</span>
        <Button type="button" variant="ghost" size="sm" onClick={() => void onCopy()}>
          {copied ? <Check /> : <Copy />}
          {copied ? 'Copied' : 'Copy'}
        </Button>
      </div>
      <pre className="whitespace-pre-wrap p-4 font-mono text-meta leading-relaxed text-foreground [font-variant-ligatures:none] [overflow-wrap:anywhere] [tab-size:2]">{code}</pre>
    </section>
  )
}
