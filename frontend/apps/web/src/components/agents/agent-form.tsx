import { useCallback, useState } from 'react'
import { createAgent as apiCreateAgent, getAgent as apiGetAgent, updateAgent as apiUpdateAgent, type Agent } from '@/api/agents'
import { agentManifest, importCommand } from '@/calc/agent-code'
import {
  agentDraftProblems,
  createAgentRequestFromDraft,
  draftFromAgent,
  hasAgentDraftProblems,
  specFromDraft,
  updateAgentRequestFromDraft,
  type AgentDraft,
} from '@/calc/agent-draft'
import { codingAgentPrompt } from '@/calc/coding-agent-prompt'
import { pinnedEnvironment } from '@/calc/environment-choices'
import { AlertBanner, BlockedAction, reasonList, useConfirm } from '@/components/branded'
import { CodeBlock } from '@/components/shared/code-block'
import { CopyWell } from '@/components/shared/copy-well'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { SplitScreen } from '@/components/split-screen'
import { Button } from '@/components/ui/button'
import { SegmentedControl, type SegmentedControlOption } from '@/components/ui/segmented-control'
import { useCurrentProject } from '@/contexts/current-project-context'
import { useVersionedSave } from '@/hooks/use-versioned-save'
import { AgentFormAdvanced, type AgentFormResources } from './agent-form-advanced'
import type { AgentFields, SchemaSide } from './agent-form-fields'
import { AgentFormBasics } from './agent-form-basics'
import { StartFrom } from './start-from'
import { TryIt } from './try-it'

type View = 'basics' | 'advanced' | 'yaml'

const VIEWS: SegmentedControlOption<View>[] = [
  { value: 'basics', label: 'Basics' },
  { value: 'advanced', label: 'Advanced' },
  { value: 'yaml', label: 'View YAML' },
]
// The Basics sections the schemas are edited in.
const SCHEMA_SIDE_TITLE: Record<SchemaSide, string> = { input: 'Input', output: 'Output' }

/** `/agents/new` and `/agents/:agentId/edit`, one form for both. `create`,
 *  `update` and `reload` are the one seam to the network, so a story fakes
 *  the whole flow with plain async functions. */
export function AgentForm({
  agentId,
  baseVersion: initialBaseVersion,
  initialDraft,
  agents,
  create = apiCreateAgent,
  update = apiUpdateAgent,
  reload = apiGetAgent,
  onCreated,
  onSaved,
  onDiscard,
  ...resources
}: AgentFormResources & {
  /** Absent until the agent has been created. */
  agentId?: string
  /** Edit only: the version this draft was loaded from. */
  baseVersion?: number
  initialDraft: AgentDraft
  /** The project's agents, for a new one to copy. */
  agents: Agent[]
  create?: typeof apiCreateAgent
  update?: typeof apiUpdateAgent
  reload?: typeof apiGetAgent
  /** Created by a try, with the form still open on it. */
  onCreated: (agent: Agent) => void
  onSaved: (agent: Agent) => void
  onDiscard: () => void
}) {
  const { models, environments, connections } = resources
  const project = useCurrentProject().project!
  const confirm = useConfirm()
  const [schemaRowsProblems, setSchemaRowsProblems] = useState<Partial<Record<SchemaSide, string>>>({})
  const onSchemaRowsProblem = useCallback((side: SchemaSide, problem: string | undefined) => setSchemaRowsProblems((before) => (before[side] === problem ? before : { ...before, [side]: problem })), [])
  const rowsReasons = Object.entries(schemaRowsProblems).flatMap(([side, problem]) => (problem ? [`${SCHEMA_SIDE_TITLE[side as SchemaSide]}: ${problem}`] : []))
  const { draft, patchDraft, baseVersion, nameError, requestError, conflict, reloading, submitting, failureSlot, saveDraft, handleSave, handleReload } = useVersionedSave({
    initialDraft,
    initialBaseVersion,
    blocked: (current) => hasAgentDraftProblems(agentDraftProblems(current)) || rowsReasons.length > 0,
    save: (current, base) => (agentId ? update(agentId, updateAgentRequestFromDraft(current, base!)) : create(createAgentRequestFromDraft(current))),
    reload: () => reload(agentId!),
    reloadFailure: 'The agent could not be reloaded.',
    onSaved,
  })
  const [view, setView] = useState<View>('basics')
  const [touched, setTouched] = useState<AgentFields['touched']>({})
  const [example, setExample] = useState<Record<string, unknown>>()
  /** The draft as the last starting point left it: anything else was typed. */
  const [started, setStarted] = useState(initialDraft)
  const [savedDraft, setSavedDraft] = useState(agentId ? initialDraft : null)

  const problems = agentDraftProblems(draft)
  const yamlProblem = problems.inputSchema ?? problems.outputSchema ?? problems.artifacts ?? problems.minFiles ?? problems.maxFiles
  const reasons = [...Object.values(problems), ...rowsReasons]
  const fields: AgentFields = { draft, patch: patchDraft, problems, nameError, touched, onTouch: (field) => setTouched((before) => ({ ...before, [field]: true })), onSchemaRowsProblem, disabled: submitting }
  const unsaved = draft !== savedDraft

  async function saveToTry(): Promise<Agent | null> {
    const saved = await saveDraft()
    if (!saved) return null
    setSavedDraft(draft)
    if (!agentId) onCreated(saved)
    return saved
  }

  /** False when there was typing to lose and the person kept it. */
  async function startFrom(title: string, start: Partial<AgentDraft>, nextExample?: Record<string, unknown>): Promise<boolean> {
    const typed = JSON.stringify(draft) !== JSON.stringify(started)
    if (typed && !(await confirm({ title: `Start from ${title}?`, description: 'This replaces your unsaved changes.', confirmLabel: 'Replace draft' }))) return false
    setStarted({ ...draft, ...start })
    patchDraft(start)
    setExample(nextExample)
    return true
  }

  function copyAgent(agent: Agent) {
    const pinned = pinnedEnvironment(environments, agent.currentVersion.environmentVersionId)
    return startFrom(agent.name, { ...draftFromAgent(agent, pinned?.environment.id ?? ''), name: `${agent.name}-copy` })
  }

  const nextVersion = (baseVersion ?? 0) + 1
  return (
    <SplitScreen
      title={agentId ? `Edit ${initialDraft.name || draft.name}` : 'New agent'}
      asideLabel="Try it"
      actions={
        <>
          <SegmentedControl options={VIEWS} value={view} onValueChange={setView} aria-label="Edit as" />
          <Button type="button" variant="ghost" onClick={onDiscard} disabled={submitting}>
            Discard
          </Button>
          <BlockedAction reason={reasonList(reasons)}>
            <Button type="button" onClick={() => void handleSave()} loading={submitting} loadingText={agentId ? 'Saving' : 'Creating agent'}>
              {agentId ? `Save version ${nextVersion}` : 'Create agent'}
            </Button>
          </BlockedAction>
        </>
      }
      aside={
        <TryIt
          inputSchemaText={draft.inputSchemaText}
          outputSchemaText={draft.outputSchemaText}
          connectionNames={draft.mcpConnections.map(({ connectionName }) => connectionName)}
          example={example}
          problems={reasons}
          saveNote={unsaved ? `Saves version ${nextVersion} as the default for new sessions, then starts a run.` : `Runs version ${baseVersion}.`}
          submitLabel={unsaved ? 'Save and run' : 'Run'}
          save={saveToTry}
        />
      }
    >
      <div ref={failureSlot} className="flex flex-col gap-4 pt-5 empty:hidden">
        {conflict && (
          <AlertBanner tone="danger" action={{ label: 'Keep my draft', onClick: () => void handleReload(), disabled: reloading }}>
            Someone saved a newer version. Saving your draft can overwrite their changes. Discard your draft to start from the latest version.
          </AlertBanner>
        )}
        {requestError && <RequestErrorCard message={requestError} />}
      </div>
      {view === 'basics' && (
        <>
          {!agentId && (
            <StartFrom
              agents={agents}
              prompt={codingAgentPrompt({
                project,
                model: models[0]?.name ?? 'MODEL_NAME',
                environment: environments[0]?.environment.name ?? 'ENVIRONMENT_NAME',
                connections: connections.map(({ name }) => name),
              })}
              onTemplate={(template) => (template ? startFrom(template.title, template.draft, template.example) : startFrom('a blank agent', initialDraft))}
              onCopyAgent={copyAgent}
            />
          )}
          <AgentFormBasics fields={fields} models={models} connections={connections} skillBundles={resources.skillBundles} onOpenAdvanced={() => setView('advanced')} />
        </>
      )}
      {view === 'advanced' && <AgentFormAdvanced {...resources} fields={fields} editing={agentId !== undefined} />}
      {view === 'yaml' && <AgentYaml draft={draft} resources={resources} blocked={Boolean(yamlProblem)} projectId={project.id} />}
    </SplitScreen>
  )
}

function AgentYaml({ draft, resources: { models, environments }, blocked, projectId }: { draft: AgentDraft; resources: AgentFormResources; blocked: boolean; projectId: string }) {
  if (blocked) return <p className="py-6.5 text-body text-fg-muted">Fix the schema or artifact errors to see the file.</p>
  const names = {
    name: draft.name.trim() || 'AGENT_NAME',
    description: draft.description.trim(),
    model: models.find(({ id }) => id === draft.configuredModelId)?.name ?? 'MODEL_NAME',
    environment: environments.find(({ environment }) => environment.id === draft.environmentId)?.environment.name ?? 'ENVIRONMENT_NAME',
  }
  return (
    <div className="flex flex-col gap-4 py-6.5">
      <p className="text-body">Replace any placeholder names, save the file as <code>agent.yaml</code> and run the import command below.</p>
      <CodeBlock code={agentManifest(names, specFromDraft(draft))} label="Agent file" />
      <CopyWell value={importCommand(projectId)} label="import command" />
    </div>
  )
}
