import { useState } from 'react'
import { Check, Copy } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { copyText } from '@/lib/clipboard'

const COPIED_TIMEOUT_MS = 1_500

/** Code to take away, with Copy above it. The label is for screen readers. */
export function CodeBlock({ code, label }: { code: string; label: string }) {
  const [copied, setCopied] = useState(false)

  async function onCopy() {
    await copyText(code)
    setCopied(true)
    window.setTimeout(() => setCopied(false), COPIED_TIMEOUT_MS)
  }

  return (
    <section aria-label={label} className="min-w-0 rounded-lg border border-border-subtle bg-[var(--well)]">
      <div className="flex justify-end pr-2 pt-1.5">
        <Button type="button" variant="ghost" size="sm" onClick={() => void onCopy()}>
          {copied ? <Check /> : <Copy />}
          {copied ? 'Copied' : 'Copy'}
        </Button>
      </div>
      <pre className="overflow-x-auto px-4 pb-4 font-mono text-meta leading-relaxed text-foreground [font-variant-ligatures:none] [tab-size:4]">{code}</pre>
    </section>
  )
}
