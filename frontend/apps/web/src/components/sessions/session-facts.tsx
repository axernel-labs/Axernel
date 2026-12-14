import { Link } from 'react-router-dom'
import type { AgentRunner } from '@/api/contract'
import type { Session, SessionUsage } from '@/api/sessions'
import { RUNNER_LABEL } from '@/calc/agent-draft'
import { formatCost, formatTokens, sessionUsageCoverage } from '@/calc/usage-format'
import { absoluteAge, DetailList, DetailRow, EyebrowLabel } from '@/components/branded'
import { agentPath } from '@/lib/routes'

export type SessionFactsProps = {
  session: Session
  agentName: string
  /** The version the session is pinned to, and the agent's newest one. */
  pinnedVersion: number
  latestVersion?: number
  modelName?: string
  runner?: AgentRunner
  environmentName?: string
  computeName?: string
  usage: SessionUsage | null
}

function versionLabel(pinned: number, latest: number | undefined): string {
  return latest !== undefined && latest > pinned ? `Version ${pinned}, latest is ${latest}` : `Version ${pinned}`
}

function idleTimeout(minutes: number | undefined): string {
  if (minutes === undefined) return 'None configured'
  return minutes === 0 ? 'Never deleted for idling' : `${minutes} min`
}

/**
 * What stays true of the session while its runs come and go, beside the
 * timeline: the agent version it is pinned to, where it runs, its files and
 * metadata, and what its runs have used so far.
 */
export function SessionFacts({ session, agentName, pinnedVersion, latestVersion, modelName, runner, environmentName, computeName, usage }: SessionFactsProps) {
  const metadata = Object.entries(session.metadata)
  return (
    <aside className="flex flex-col gap-6">
      <section className="flex flex-col gap-1">
        <EyebrowLabel tone="muted">Session</EyebrowLabel>
        <DetailList>
          <DetailRow label="Agent">
            <Link to={agentPath(session.agentId)} className="min-w-0 truncate underline decoration-border-strong underline-offset-4 hover:decoration-foreground">
              {agentName}
            </Link>
          </DetailRow>
          <DetailRow label="Agent version">{versionLabel(pinnedVersion, latestVersion)}</DetailRow>
          <DetailRow label="Model">{modelName}</DetailRow>
          <DetailRow label="Runner">{runner && RUNNER_LABEL[runner]}</DetailRow>
          <DetailRow label="Environment">{environmentName}</DetailRow>
          <DetailRow label="Compute" title={session.computeProviderId}>
            {computeName ?? <span className="truncate font-mono text-meta">{session.computeProviderId}</span>}
          </DetailRow>
          <DetailRow label="Idle timeout">{idleTimeout(session.computeIdleTimeoutMinutes)}</DetailRow>
          <DetailRow label="Checkpoints">{session.checkpointEnabled ? 'Saved after each run' : 'Off'}</DetailRow>
          <DetailRow label="Created">{absoluteAge(session.createdAt)}</DetailRow>
          <DetailRow label="Closed">{absoluteAge(session.closedAt)}</DetailRow>
        </DetailList>
      </section>

      {session.attachments.length > 0 && (
        <section className="flex flex-col gap-1">
          <EyebrowLabel tone="muted">Files for every run</EyebrowLabel>
          <ul className="flex flex-col gap-1">
            {session.attachments.map((attachment) => (
              <li key={attachment.fileId} className="text-body">
                <span className="font-mono text-meta text-foreground">{attachment.name}</span>
                {attachment.description && <span className="block text-meta text-fg-muted">{attachment.description}</span>}
              </li>
            ))}
          </ul>
        </section>
      )}

      {metadata.length > 0 && (
        <section className="flex flex-col gap-1">
          <EyebrowLabel tone="muted">Metadata</EyebrowLabel>
          <DetailList>
            {metadata.map(([key, value]) => (
              <DetailRow key={key} label={key}>
                {value || ' '}
              </DetailRow>
            ))}
          </DetailList>
        </section>
      )}

      {usage && (
        <section className="flex flex-col gap-1">
          <EyebrowLabel tone="muted">Usage so far</EyebrowLabel>
          <DetailList>
            <DetailRow label="Runs">{sessionUsageCoverage(usage)}</DetailRow>
            {usage.recordedRuns > 0 && (
              <>
                <DetailRow label="Tokens in">{formatTokens(usage.inputTokens)}</DetailRow>
                <DetailRow label="Tokens out">{formatTokens(usage.outputTokens)}</DetailRow>
                <DetailRow label="Requests">{formatTokens(usage.requests)}</DetailRow>
                <DetailRow label="Cost">{formatCost(usage.costUsd)}</DetailRow>
              </>
            )}
          </DetailList>
        </section>
      )}
    </aside>
  )
}
