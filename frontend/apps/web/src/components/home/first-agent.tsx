import { useState } from 'react'
import { Check, Copy } from 'lucide-react'
import { Link } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { copyText } from '@/lib/clipboard'
import { ROUTES } from '@/lib/routes'

/** A project with no agents: the two ways to make one. */
export function FirstAgent({ prompt, organisationName }: { prompt: string; organisationName: string }) {
  const [shown, setShown] = useState(false)
  const [copied, setCopied] = useState(false)

  async function copy() {
    await copyText(prompt)
    setCopied(true)
  }

  return (
    <section aria-labelledby="first-agent" className="mt-10">
      <h2 id="first-agent" className="mb-4 text-[18px] font-semibold">
        Create your first agent
      </h2>
      <div className="grid gap-4 md:grid-cols-2">
        <div className="rounded-lg border border-border p-6">
          <h3 className="text-title font-semibold">With your coding agent</h3>
          <p className="mb-4.5 mt-1.5 text-body text-fg-muted">Paste this prompt into Claude Code, Codex or Cursor. It writes the agent as a file, imports it here, and calls it from your code.</p>
          <div className="flex flex-wrap gap-2">
            <Button type="button" onClick={() => void copy()}>
              {copied ? <Check /> : <Copy />}
              {copied ? 'Copied' : 'Copy prompt'}
            </Button>
            <Button type="button" variant="outline" aria-expanded={shown} onClick={() => setShown(!shown)}>
              {shown ? 'Hide prompt' : 'Show prompt'}
            </Button>
          </div>
        </div>
        <div className="rounded-lg border border-border p-6">
          <h3 className="text-title font-semibold">In the console</h3>
          <p className="mb-4.5 mt-1.5 text-body text-fg-muted">{`Describe the job, pick its tools and test it as you go. Connections and skills from ${organisationName} are already here.`}</p>
          <Button asChild variant="outline">
            <Link to={ROUTES.newAgent}>New agent</Link>
          </Button>
        </div>
      </div>
      {shown && <pre className="mt-4 max-h-[360px] overflow-auto whitespace-pre-wrap rounded-lg border border-border-subtle bg-[var(--well)] p-5 font-mono text-meta">{prompt}</pre>}
    </section>
  )
}
