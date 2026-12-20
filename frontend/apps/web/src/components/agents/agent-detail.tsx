import { Link, useSearchParams } from 'react-router-dom'
import type { Agent, AgentVersion } from '@/api/agents'
import { agentManifest, callCode, importCommand, type CodeLanguage } from '@/calc/agent-code'
import type { PinnedEnvironment } from '@/calc/environment-choices'
import { AlertBanner, PageHeader, SectionHeader } from '@/components/branded'
import { CredentialsNote } from '@/components/home/run-from-code'
import { SessionList } from '@/components/sessions/session-list'
import { CodeBlock } from '@/components/shared/code-block'
import { CopyWell } from '@/components/shared/copy-well'
import { TextWell } from '@/components/shared/text-well'
import { VersionHistory } from '@/components/shared/version-history'
import { Button } from '@/components/ui/button'
import { SegmentedControl, type SegmentedControlOption } from '@/components/ui/segmented-control'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useCurrentProject } from '@/contexts/current-project-context'
import { useAgentCall } from '@/hooks/use-agent-call'
import { editAgentPath, ROUTES, runAgentPath } from '@/lib/routes'
import { AgentFacts } from './agent-facts'
import { AgentOverview } from './agent-overview'

const TABS = [
  { value: 'overview', label: 'Overview' },
  { value: 'sessions', label: 'Sessions' },
  { value: 'setup', label: 'Setup' },
  { value: 'code', label: 'Use in code' },
] as const

const LANGUAGES: SegmentedControlOption<CodeLanguage>[] = [
  { value: 'go', label: 'Go' },
  { value: 'http', label: 'HTTP' },
  { value: 'yaml', label: 'YAML' },
]

type AgentDetailProps = {
  agent: Agent
  /** The version Setup shows. */
  shown: AgentVersion
  versions: AgentVersion[]
  modelName?: string
  defaultMaxOutputTokens?: number
  environment?: PinnedEnvironment
  secretNames: Record<string, string>
}

/** The `/agents/:agentId` body. `?tab=` says which view, `?version=` which
 *  version Setup reads; both are in the address so a link opens the same thing. */
export function AgentDetail(props: AgentDetailProps) {
  const { agent } = props
  const [searchParams, setSearchParams] = useSearchParams()
  // An older version is only ever read in Setup.
  const asked = searchParams.has('version') ? 'setup' : searchParams.get('tab')
  const tab = TABS.find(({ value }) => value === asked)?.value ?? 'overview'
  const open = (next: string) => setSearchParams({ tab: next }, { replace: true })

  return (
    <Tabs value={tab} onValueChange={open} className="gap-0">
      <PageHeader
        title={agent.name}
        subtitle={agent.description}
        back={{ to: ROUTES.agents, label: 'Agents' }}
        actions={
          <>
            <Button asChild variant="outline">
              <Link to={editAgentPath(agent.id)}>Edit</Link>
            </Button>
            <Button asChild>
              <Link to={runAgentPath(agent.id)}>Run</Link>
            </Button>
          </>
        }
      />
      <TabsList className="mb-7 self-start">
        {TABS.map(({ value, label }) => (
          <TabsTrigger key={value} value={value}>
            {label}
          </TabsTrigger>
        ))}
      </TabsList>
      <TabsContent value="overview">
        <AgentOverview agent={agent} onOpenCode={() => open('code')} onOpenSessions={() => open('sessions')} />
      </TabsContent>
      <TabsContent value="sessions">
        <SessionList agentId={agent.id} />
      </TabsContent>
      <TabsContent value="setup">
        <AgentSetup {...props} onShowCurrent={() => open('setup')} />
      </TabsContent>
      <TabsContent value="code">
        <AgentCode {...props} />
      </TabsContent>
    </Tabs>
  )
}

function AgentSetup({ agent, shown, versions, modelName, defaultMaxOutputTokens, environment, secretNames, onShowCurrent }: AgentDetailProps & { onShowCurrent: () => void }) {
  const current = agent.currentVersion
  const { spec } = shown
  return (
    <div className="flex flex-col gap-6">
      {shown.id !== current.id && (
        <AlertBanner tone="info" action={{ label: 'Show the current version', onClick: onShowCurrent }}>
          {`Viewing version ${shown.version}. New sessions use version ${current.version} by default.`}
        </AlertBanner>
      )}
      <div className="flex gap-8">
        <div className="flex min-w-0 flex-1 flex-col gap-6">
          <TextWell label="Instructions" text={spec.instructions} />
          {spec.inputSchema ? <TextWell label="Input schema" text={JSON.stringify(spec.inputSchema, null, 2)} json /> : <p className="text-meta text-fg-muted">Accepts any JSON input.</p>}
          <TextWell label="Output schema" text={JSON.stringify(spec.outputSchema, null, 2)} json />
        </div>
        <div className="flex w-[320px] flex-none flex-col gap-4">
          <AgentFacts version={shown} modelName={modelName} defaultMaxOutputTokens={defaultMaxOutputTokens} environment={environment} secretNames={secretNames} />
          <VersionHistory versions={versions} currentId={current.id} shownId={shown.id} currentSearch="?tab=setup" />
        </div>
      </div>
    </div>
  )
}

/** Always the current version: that is the one a new session starts on. */
function AgentCode({ agent, modelName, environment }: AgentDetailProps) {
  const project = useCurrentProject().project!
  const [searchParams, setSearchParams] = useSearchParams()
  const language = LANGUAGES.find(({ value }) => value === searchParams.get('language'))?.value ?? 'go'
  const call = useAgentCall(agent)
  const { configuredModelId, environmentVersionId, spec } = agent.currentVersion
  const names = { name: agent.name, description: agent.description, model: modelName ?? configuredModelId, environment: environment?.environment.name ?? environmentVersionId }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <SegmentedControl options={LANGUAGES} value={language} onValueChange={(next) => setSearchParams({ tab: 'code', language: next }, { replace: true })} aria-label="Language" />
        <CopyWell value={agent.id} label="agent ID" className="w-[420px]" />
      </div>
      {language === 'yaml' ? (
        <>
          <CodeBlock code={agentManifest(names, spec)} label="Agent file" />
          <section>
            <SectionHeader title="Import agent.yaml" hint={`This command targets ${project.name}. For another project, change the project ID and check the model and environment names.`} />
            <CopyWell value={importCommand(project.id)} label="import command" />
          </section>
        </>
      ) : (
        <div>
          <CodeBlock code={callCode(call, language)} label="Code that runs this agent" />
          <CredentialsNote needsAuthorization={!!call.session.mcpCredentials?.length} />
        </div>
      )}
      <p className="text-meta text-fg-muted">
        <Link to={runAgentPath(agent.id)} className="underline underline-offset-3 hover:text-foreground">
          Open the run form
        </Link>, enter your input and select Code. You can copy the example without starting a run.
      </p>
    </div>
  )
}
