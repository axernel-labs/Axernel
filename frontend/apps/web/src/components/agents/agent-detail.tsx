import { Link } from 'react-router-dom'
import type { Agent, AgentVersion } from '@/api/agents'
import type { PinnedEnvironment } from '@/calc/environment-choices'
import { AlertBanner, PageHeader } from '@/components/branded'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { editAgentPath, ROUTES } from '@/lib/routes'
import { AgentFacts } from './agent-facts'
import { TextWell } from '@/components/shared/text-well'
import { VersionHistory } from '@/components/shared/version-history'

/** The `/agents/:agentId` body: one version of the agent (the current one
 *  unless an older one was picked from its history). The version badge
 *  portals beside the title, the actions into the header's right slot. */
export function AgentDetail({
  agent,
  shown,
  versions,
  modelName,
  environment,
  secretNames,
  onShowCurrent,
}: {
  agent: Agent
  /** The version on screen. */
  shown: AgentVersion
  versions: AgentVersion[]
  modelName?: string
  environment?: PinnedEnvironment
  secretNames: Record<string, string>
  onShowCurrent: () => void
}) {
  const current = agent.currentVersion
  const { spec } = shown

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        identity={<Badge variant="secondary">{`Version ${current.version}`}</Badge>}
        actions={
          <>
            <Button asChild variant="outline">
              <Link to={editAgentPath(agent.id)}>Edit</Link>
            </Button>
            <Button asChild>
              <Link to={`${ROUTES.newSession}?agentId=${encodeURIComponent(agent.id)}`}>Start session</Link>
            </Button>
          </>
        }
      />
      {shown.id !== current.id && (
        <AlertBanner tone="info" action={{ label: 'Show the current version', onClick: onShowCurrent }}>
          {`You are reading version ${shown.version}. Version ${current.version} is current, and new sessions use it.`}
        </AlertBanner>
      )}
      {agent.description && <p className="text-body text-fg-2">{agent.description}</p>}
      <div className="flex gap-8">
        <div className="flex min-w-0 max-w-[760px] flex-1 flex-col gap-6">
          <TextWell label="Instructions" text={spec.instructions} />
          {spec.inputSchema ? <TextWell label="Input schema" text={JSON.stringify(spec.inputSchema, null, 2)} json /> : <p className="text-meta text-fg-muted">No input schema: a run takes no data.</p>}
          <TextWell label="Output schema" text={JSON.stringify(spec.outputSchema, null, 2)} json />
        </div>
        <div className="flex w-[320px] flex-none flex-col gap-4">
          <AgentFacts version={shown} modelName={modelName} environment={environment} secretNames={secretNames} />
          <VersionHistory versions={versions} currentId={current.id} shownId={shown.id} />
        </div>
      </div>
    </div>
  )
}
