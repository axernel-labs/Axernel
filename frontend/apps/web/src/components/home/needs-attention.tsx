import { Link } from 'react-router-dom'
import type { LastRun } from '@/calc/last-runs'
import { relativeAge } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { mcpConnectionPath, ROUTES, runAgentPath, sessionPath } from '@/lib/routes'
import { cn } from '@/lib/utils'

export type BrokenAuthorization = { id: string; name: string; connectionId: string; connectionName: string }

function Notice({ title, from, to, action, tone }: { title: string; from: string; to: string; action: { label: string; to: string }; tone: 'danger' | 'warn' }) {
  return (
    <li className={cn('flex flex-wrap items-center gap-4 rounded-lg px-4 py-3.5', tone === 'danger' ? 'bg-danger-bg' : 'bg-warn-bg')}>
      <div className="min-w-0 flex-[1_1_320px]">
        <p className="truncate text-name font-medium text-foreground" title={title}>
          {title}
        </p>
        <Link to={to} className="text-meta text-fg-2 underline underline-offset-3">
          {from}
        </Link>
      </div>
      <Button asChild variant="outline">
        <Link to={action.to}>{action.label}</Link>
      </Button>
    </li>
  )
}

/** What only a person can fix: runs that failed and authorizations that
 *  stopped working. Questions an agent asks are not here: the app that
 *  started the session answers those. */
export function NeedsAttention({ failures, authorizations, agentNames }: { failures: LastRun[]; authorizations: BrokenAuthorization[]; agentNames: Map<string, string> }) {
  if (failures.length + authorizations.length === 0) return null
  return (
    <section aria-labelledby="needs-attention" className="mt-9">
      <div className="mb-2.5 flex items-center justify-between">
        <h2 id="needs-attention" className="text-title font-semibold">
          Needs attention
        </h2>
        {failures.length > 0 && (
          <Button asChild variant="ghost" size="sm">
            <Link to={`${ROUTES.sessions}?view=failed`}>All failed sessions</Link>
          </Button>
        )}
      </div>
      <ul className="flex flex-col gap-2">
        {authorizations.map(({ id, name, connectionId, connectionName }) => (
          <Notice
            key={id}
            tone="warn"
            title={`The ${name} authorization for ${connectionName} stopped working`}
            from={`${connectionName} connection`}
            to={mcpConnectionPath(connectionId)}
            action={{ label: 'Fix it', to: mcpConnectionPath(connectionId) }}
          />
        ))}
        {failures.map(({ session, run }) => (
          <Notice
            key={session.id}
            tone="danger"
            title={run?.status.failure?.message ?? 'The last run failed'}
            from={[session.name, agentNames.get(session.agentId), relativeAge(session.createdAt)].filter(Boolean).join(', ')}
            to={sessionPath(session.id)}
            action={{ label: 'Run it again', to: runAgentPath(session.agentId) }}
          />
        ))}
      </ul>
    </section>
  )
}
