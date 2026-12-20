import { useState } from 'react'
import { Play } from 'lucide-react'
import type { Agent } from '@/api/agents'
import type { ComputeProvider } from '@/api/compute-providers'
import type { PlatformFile } from '@/api/files'
import type { AttachmentInput, CreateRunRequest } from '@/api/runs'
import { callCode, type AgentCall } from '@/calc/agent-code'
import { countOf } from '@/calc/count-of'
import { listInWords } from '@/calc/list-in-words'
import { blankSessionSettings, runTimeout, sessionRequest, sessionSettingsSummary, type SessionDraftErrors } from '@/calc/session-draft'
import { BlockedAction, FieldShell, reasonList } from '@/components/branded'
import { CredentialsNote } from '@/components/home/run-from-code'
import { CodeBlock } from '@/components/shared/code-block'
import { OpenInTab } from '@/components/shared/open-in-tab'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { SettingsDisclosure } from '@/components/shared/settings-disclosure'
import { SplitScreen, SplitSection } from '@/components/split-screen'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { SegmentedControl, type SegmentedControlOption } from '@/components/ui/segmented-control'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useCurrentProject } from '@/contexts/current-project-context'
import { useMCPAuthorizations } from '@/hooks/use-mcp-authorizations'
import { useRunInput } from '@/hooks/use-run-input'
import { useFirstRun } from '@/hooks/use-first-run'
import { agentPath } from '@/lib/routes'
import { AttachmentsPicker } from './attachments-picker'
import { MCPAuthorizationFields } from './mcp-authorization-fields'
import { RunInputEditor } from './run-input-editor'
import { SessionSettingsFields, type SessionSettings } from './session-settings-fields'
import { RunResult } from './run-result'

const LANGUAGES: SegmentedControlOption<'go' | 'http'>[] = [
  { value: 'go', label: 'Go' },
  { value: 'http', label: 'HTTP' },
]

type RunAgentFormProps = {
  agents: Agent[]
  files: PlatformFile[]
  providers: ComputeProvider[]
  initialAgentId?: string
  onUploadFile: (file: File) => Promise<PlatformFile>
}

/** `/run`: one agent, one input, and everything a session or run can be given.
 *  The result and the same run as code sit beside it. */
export function RunAgentForm({ agents, initialAgentId, files, providers, onUploadFile }: RunAgentFormProps) {
  const [agentId, setAgentId] = useState(agents.find(({ id }) => id === initialAgentId)?.id ?? agents[0].id)
  const [settings, setSettings] = useState<SessionSettings>(blankSessionSettings)
  // Kept here with the settings that may attach them, so their names carry over too.
  const [uploaded, setUploaded] = useState<PlatformFile[]>([])
  const agent = agents.find(({ id }) => id === agentId)!
  async function upload(file: File): Promise<PlatformFile> {
    const added = await onUploadFile(file)
    setUploaded((before) => [added, ...before])
    return added
  }
  // Another agent takes another input and other connections; the settings carry over.
  return <AgentRun key={agent.currentVersion.id} agent={agent} agents={agents} onAgentChange={setAgentId} settings={settings} onSettingsChange={setSettings} files={[...uploaded, ...files]} providers={providers} onUploadFile={upload} />
}

function AgentRun({
  agent,
  agents,
  onAgentChange,
  settings,
  onSettingsChange,
  files,
  providers,
  onUploadFile,
}: Omit<RunAgentFormProps, 'initialAgentId'> & {
  agent: Agent
  onAgentChange: (agentId: string) => void
  settings: SessionSettings
  onSettingsChange: (change: (before: SessionSettings) => SessionSettings) => void
}) {
  const { id: agentVersionId, version, spec } = agent.currentVersion
  const project = useCurrentProject().project!
  const input = useRunInput(spec.inputSchema)
  const mcp = useMCPAuthorizations('session', spec.mcpConnections)
  const sessionDefaults = mcp.fields.flatMap(({ connectionId, selectedId }) => (selectedId ? [{ connectionId, authorizationId: selectedId }] : []))
  const runMCP = useMCPAuthorizations('run', spec.mcpConnections, sessionDefaults)
  const [timeout, setTimeoutText] = useState('')
  const [runFiles, setRunFiles] = useState<AttachmentInput[]>([])
  const [errors, setErrors] = useState<SessionDraftErrors & { timeout?: string }>({})
  // Two pickers may upload at once; Run waits for both.
  const [uploads, setUploads] = useState(0)
  const onUploadingChange = (uploading: boolean) => setUploads((before) => before + (uploading ? 1 : -1))
  const [starting, setStarting] = useState(false)
  const [refusal, setRefusal] = useState<string | null>(null)
  const [panel, setPanel] = useState<'result' | 'code'>('result')
  const { firstRun, start } = useFirstRun()

  const session = sessionRequest({ ...settings, agentVersionId })
  const limit = runTimeout(timeout)
  // A run's authorizations are asked about only once the session's are settled:
  // until then they are the same question twice.
  const blockers = mcp.blockers.length > 0 ? [...mcp.blockers] : [...runMCP.blockers]
  if (uploads > 0) blockers.push('Wait for the file upload to finish.')

  const runRequest = (data: unknown): CreateRunRequest => ({
    input: { data, ...(runFiles.length > 0 ? { attachments: runFiles } : {}) },
    ...(limit.minutes === null ? {} : { timeoutMinutes: limit.minutes }),
    ...runMCP.request,
  })

  async function run() {
    setErrors({ ...(session.ok ? {} : session.errors), timeout: limit.error })
    const checked = input.attempt()
    if (!checked.ok || !session.ok || limit.error) return
    setStarting(true)
    setRefusal(null)
    setPanel('result')
    try {
      await start({ ...session.request, ...mcp.request }, runRequest(checked.value))
    } catch (error) {
      setRefusal(await mcp.refreshAfterRefusal(error))
    } finally {
      setStarting(false)
    }
  }

  const call: AgentCall = {
    project,
    agent,
    session: { ...(session.ok ? session.request : { agentVersionId }), ...mcp.request },
    run: runRequest(input.current()),
    names: Object.fromEntries(files.map(({ id, name }) => [id, name])),
  }
  const runChanges = [timeout.trim() && 'a time limit', runFiles.length > 0 && countOf(runFiles.length, 'file'), runMCP.request.mcpCredentials && 'authorizations'].filter((word): word is string => Boolean(word))

  return (
    <SplitScreen
      title="Run an agent"
      subtitle="Test it here before calling it from your code."
      asideLabel="Result"
      actions={
        <BlockedAction reason={reasonList(blockers)}>
          <Button type="button" onClick={() => void run()} loading={starting} loadingText="Starting">
            <Play /> {firstRun ? 'Run again in a new session' : 'Run'}
          </Button>
        </BlockedAction>
      }
      aside={
        <Tabs value={panel} onValueChange={(next) => setPanel(next as 'result' | 'code')} className="gap-4">
          <TabsList className="self-start">
            <TabsTrigger value="result">Result</TabsTrigger>
            <TabsTrigger value="code">Code</TabsTrigger>
          </TabsList>
          <TabsContent value="result">
            {refusal && <RequestErrorCard message={refusal} />}
            {firstRun ? <RunResult firstRun={firstRun} outputSchema={spec.outputSchema} /> : !refusal && <p className="text-body text-fg-muted">Run it and the result shows up here, next to your input.</p>}
          </TabsContent>
          <TabsContent value="code">
            <RunCode call={call} />
          </TabsContent>
        </Tabs>
      }
    >
      <SplitSection title="Agent" hint="Uses its current version.">
        <FieldShell label="Agent" htmlFor="run-agent" hint={`Version ${version}${agent.description ? `. ${agent.description}` : ''}`}>
          <div className="flex items-center gap-2">
            <Select value={agent.id} onValueChange={onAgentChange} disabled={starting}>
              <SelectTrigger id="run-agent" className="min-w-0 flex-1">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {agents.map(({ id, name }) => (
                  <SelectItem key={id} value={id}>
                    {name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <OpenInTab to={agentPath(agent.id)} label="Open agent" />
          </div>
        </FieldShell>
      </SplitSection>
      <SplitSection title="Input" hint="What this run works on.">
        <RunInputEditor input={input} disabled={starting} />
      </SplitSection>
      {spec.mcpConnections.length > 0 && (
        <SplitSection title="MCP connections" hint="Whose access the agent uses.">
          <MCPAuthorizationFields mcp={mcp} disabled={starting} />
        </SplitSection>
      )}
      <SplitSection title="Session settings" hint="Fixed when the session starts. Every run uses them.">
        <SettingsDisclosure label="Session settings" summary={sessionSettingsSummary(settings)} needed={Object.keys(session.ok ? {} : errors).some((field) => field !== 'timeout')}>
          <SessionSettingsFields
            settings={settings}
            onChange={onSettingsChange}
            errors={errors}
            providers={providers}
            files={files}
            onUploadFile={onUploadFile}
            onUploadingChange={onUploadingChange}
            disabled={starting}
          />
        </SettingsDisclosure>
      </SplitSection>
      <SplitSection title="This run only" hint="Overrides for the first run. Later runs go back to the session settings.">
        <SettingsDisclosure label="This run only" summary={runChanges.length > 0 ? `Sets ${listInWords(runChanges)}` : 'Same as the session'} needed={Boolean(errors.timeout && limit.error)}>
          <FieldShell label="Time limit, minutes" htmlFor="run-timeout" error={limit.error && errors.timeout}>
            <Input id="run-timeout" inputMode="numeric" placeholder={String(spec.limits.timeoutMinutes)} value={timeout} onChange={(event) => setTimeoutText(event.target.value)} disabled={starting} />
          </FieldShell>
          <AttachmentsPicker label="Files for this run" files={files} value={runFiles} onChange={setRunFiles} onUpload={onUploadFile} onUploadingChange={onUploadingChange} disabled={starting} />
          {mcp.blockers.length === 0 && <MCPAuthorizationFields mcp={runMCP} disabled={starting} />}
        </SettingsDisclosure>
      </SplitSection>
    </SplitScreen>
  )
}

function RunCode({ call }: { call: AgentCall }) {
  const [language, setLanguage] = useState<'go' | 'http'>('go')
  return (
    <div className="flex flex-col gap-3">
      <p className="text-meta text-fg-muted">The same run from your code. It changes as you change it here.</p>
      <SegmentedControl options={LANGUAGES} value={language} onValueChange={setLanguage} aria-label="Language" className="self-start" />
      <div>
        <CodeBlock code={callCode(call, language)} label="Code for this run" />
        <CredentialsNote />
      </div>
    </div>
  )
}
