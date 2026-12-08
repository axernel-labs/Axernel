import { useState } from 'react'
import { Check, Copy } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { copyText } from '@/lib/clipboard'
import { cn } from '@/lib/utils'

const COPIED_TIMEOUT_MS = 1_500

/** A machine value you take: one line in a grey well, with Copy riding inside it (§9). */
export function CopyWell({ value, label, className }: { value: string; label: string; className?: string }) {
  const [copied, setCopied] = useState(false)

  async function onCopy() {
    await copyText(value)
    setCopied(true)
    window.setTimeout(() => setCopied(false), COPIED_TIMEOUT_MS)
  }

  return (
    <div className={cn('flex h-10 min-w-0 items-center gap-2 rounded-md bg-[var(--control)] pl-3 pr-1', className)}>
      <span className="min-w-0 flex-1 truncate font-mono text-meta text-fg-2" title={value}>
        {value}
      </span>
      <Button type="button" variant="ghost" size="sm" aria-label={`Copy ${label}`} onClick={() => void onCopy()}>
        {copied ? <Check /> : <Copy />}
        {copied ? 'Copied' : 'Copy'}
      </Button>
    </div>
  )
}
