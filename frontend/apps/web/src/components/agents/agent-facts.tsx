import type { ReactNode } from 'react'
import { ExternalLink } from 'lucide-react'
import { Link } from 'react-router-dom'
import type { AgentVersion } from '@/api/agents'
import { ALL_TOOLS, builtinToolsSummary, HARNESS_LABEL } from '@/calc/agent-draft'
import { countOf } from '@/calc/count-of'
import type { PinnedEnvironment } from '@/calc/environment-choices'
import { DetailList, DetailRow, Panel } from '@/components/branded'
import { environmentPath, organisationSettingsPath } from '@/lib/routes'
import { cn } from '@/lib/utils'

/** A list of named things: the name in mono with where it applies beside it,
 *  then what it is on the line under. */
function FactPanel({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Panel title={title}>
      <ul className="flex flex-col gap-3">{children}</ul>
    </Panel>
  )
}

function Fact({ name, where, children }: { name: string; where: string; children?: string }) {
  return (
    <li className="flex flex-col gap-0.5 text-meta">
      <div className="flex items-baseline justify-between gap-3">
        <span className="min-w-0 truncate font-mono font-medium text-foreground" title={name}>
          {name}
        </span>
        <span className="flex-none text-fg-muted">{where}</span>
      </div>
      {children && (
        <span className="truncate text-fg-2" title={children}>
          {children}
        </span>
      )}
    </li>
  )
}

/** A name that opens its own page in another tab, so the page being read
 *  stays where it is. */
function OpensInTab({ to, children }: { to: string; children: string }) {
  return (
    <Link to={to} target="_blank" rel="noreferrer" title={children} className="flex min-w-0 items-center gap-1.5 underline decoration-border-strong underline-offset-2 hover:decoration-foreground">
      <span className="truncate">{children}</span>
      <ExternalLink className="size-3.5 flex-none text-fg-muted" aria-label="Opens in a new tab" />
    </Link>
  )
}

/**
 * What one agent version runs with besides its instructions and contracts:
 * the model, the environment version, the limits, and the skill bundles, MCP
 * connections, secrets and artifacts it references. A model or environment
 * this project can no longer see is named by its id.
 */
export function AgentFacts({
  version,
  modelName,
  defaultMaxOutputTokens,
  environment,
  secretNames,
  className,
}: {
  version: AgentVersion
  modelName?: string
  defaultMaxOutputTokens?: number
  environment?: PinnedEnvironment
  /** Project secret names by id. */
  secretNames: Record<string, string>
  className?: string
}) {
  const { spec } = version
  const outputLimit = spec.modelSettings?.maxOutputTokens?.toLocaleString('en-US')
  const modelDefault = defaultMaxOutputTokens ? `${defaultMaxOutputTokens.toLocaleString('en-US')} (model default)` : 'Model default'

  return (
    <div className={cn('flex flex-col gap-4', className)}>
      <Panel title="Configuration">
        <DetailList>
          {/* Configured models have a list and no page of their own. */}
          <DetailRow label="Model">{modelName ? <OpensInTab to={organisationSettingsPath('models')}>{modelName}</OpensInTab> : version.configuredModelId}</DetailRow>
          <DetailRow label="Harness">{spec.harness && HARNESS_LABEL[spec.harness]}</DetailRow>
          <DetailRow label="Built-in tools">{builtinToolsSummary(spec.builtinTools)}</DetailRow>
          <DetailRow label="Environment">
            {environment ? (
              <OpensInTab to={`${environmentPath(environment.environment.id)}?version=${encodeURIComponent(environment.version.id)}`}>
                {`${environment.environment.name}, version ${environment.version.version}`}
              </OpensInTab>
            ) : (
              version.environmentVersionId
            )}
          </DetailRow>
          <DetailRow label="Step limit">{countOf(spec.limits.maxSteps, 'step')}</DetailRow>
          <DetailRow label="Time limit">{countOf(spec.limits.timeoutMinutes, 'minute')}</DetailRow>
          <DetailRow label="Output limit per request">{outputLimit ?? modelDefault}</DetailRow>
        </DetailList>
      </Panel>
      {spec.skillBundles.length > 0 && (
        <FactPanel title="Skills">
          {spec.skillBundles.map((bundle) => (
            <Fact key={bundle.name} name={bundle.name} where={`Version ${bundle.version}`} />
          ))}
        </FactPanel>
      )}
      {spec.mcpConnections.length > 0 && (
        <FactPanel title="MCP connections">
          {spec.mcpConnections.map((connection) => (
            <Fact key={connection.connectionName} name={connection.connectionName} where={connection.allowedTools.includes(ALL_TOOLS) ? 'All tools' : countOf(connection.allowedTools.length, 'tool')}>
              {connection.allowedTools.includes(ALL_TOOLS) ? undefined : connection.allowedTools.join(', ')}
            </Fact>
          ))}
        </FactPanel>
      )}
      {spec.environmentSecrets.length > 0 && (
        <FactPanel title="Environment secrets">
          {spec.environmentSecrets.map((secret) => (
            <Fact key={secret.variable} name={secret.variable} where={`Version ${secret.version}`}>
              {`${secretNames[secret.secretId] ?? secret.secretId}, key ${secret.key}`}
            </Fact>
          ))}
        </FactPanel>
      )}
      {spec.dynamicArtifacts && (
        <Panel title="Artifacts">
          <DetailList>
            <DetailRow label="Mode">Dynamic</DetailRow>
            <DetailRow label="Minimum files">{spec.dynamicArtifacts.minFiles ?? 0}</DetailRow>
            <DetailRow label="Maximum files">{spec.dynamicArtifacts.maxFiles ?? 'Agent decides'}</DetailRow>
          </DetailList>
        </Panel>
      )}
      {spec.artifacts.length > 0 && (
        <FactPanel title="Artifacts">
          {spec.artifacts.map((artifact) => (
            <Fact key={artifact.name} name={artifact.fileName} where={artifact.required ? 'Required' : 'Optional'}>
              {[artifact.name, artifact.mediaType].filter(Boolean).join(', ')}
            </Fact>
          ))}
        </FactPanel>
      )}
    </div>
  )
}
