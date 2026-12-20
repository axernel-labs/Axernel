import { useState } from 'react'
import type { Agent } from '@/api/agents'
import { AGENT_TEMPLATES, type AgentTemplate } from '@/calc/agent-templates'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { copyText } from '@/lib/clipboard'
import { cn } from '@/lib/utils'

type StartFromProps = {
  agents: Agent[]
  prompt: string
  /** Both answer false when the person kept what they had typed. */
  onTemplate: (template: AgentTemplate | null) => Promise<boolean>
  onCopyAgent: (agent: Agent) => Promise<boolean>
}

/** A new agent's first choice: a worked example, one of the project's own
 *  agents, or a coding agent's prompt. */
export function StartFrom({ agents, prompt, onTemplate, onCopyAgent }: StartFromProps) {
  /** A choice's title, or the id of the agent copied. */
  const [chosen, setChosen] = useState('')
  const [copied, setCopied] = useState(false)
  const choices = [{ title: 'Blank', description: 'Describe the job yourself.', template: null }, ...AGENT_TEMPLATES.map((template) => ({ ...template, template }))]

  async function choose(choice: string, started: Promise<boolean>) {
    if (await started) setChosen(choice)
  }

  async function copyPrompt() {
    await copyText(prompt)
    setCopied(true)
  }

  return (
    <section aria-labelledby="start-from" className="py-6.5">
      <h2 id="start-from" className="mb-3 text-body font-semibold">
        Start from
      </h2>
      <div className="grid grid-cols-[repeat(auto-fit,minmax(180px,1fr))] gap-2.5">
        {choices.map(({ title, description, template }) => (
          <button
            key={title}
            type="button"
            aria-pressed={chosen === title}
            onClick={() => void choose(title, onTemplate(template))}
            className={cn('focus-ring-edge flex flex-col gap-1 rounded-lg border border-border p-3.5 text-left hover:bg-[var(--wash-hover)]', chosen === title && 'border-foreground')}
          >
            <span className="text-body font-semibold">{title}</span>
            <span className="text-meta text-fg-muted">{description}</span>
          </button>
        ))}
      </div>
      {agents.length > 0 && (
        <div className="mt-3 flex flex-wrap items-center gap-3">
          <span className="text-body text-fg-muted">Or copy one of your agents</span>
          <Select value={agents.some(({ id }) => id === chosen) ? chosen : ''} onValueChange={(id) => void choose(id, onCopyAgent(agents.find((agent) => agent.id === id)!))}>
            <SelectTrigger aria-label="Copy an agent" className="w-[280px]">
              <SelectValue placeholder="Choose an agent" />
            </SelectTrigger>
            <SelectContent>
              {agents.map(({ id, name }) => (
                <SelectItem key={id} value={id}>
                  {name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      )}
      <p className="mt-3 text-body text-fg-muted">
        Prefer your editor?{' '}
        <button type="button" onClick={() => void copyPrompt()} className="focus-ring-edge rounded-sm text-foreground underline underline-offset-4">
          {copied ? 'Copied' : 'Copy a prompt for your coding agent'}
        </button>
      </p>
    </section>
  )
}
