import { useState } from 'react'
import { Maximize2 } from 'lucide-react'
import { createAgent as apiCreateAgent, getAgent as apiGetAgent, updateAgent as apiUpdateAgent, type Agent } from '@/api/agents'
import type { ConfiguredModel } from '@/api/configured-models'
import { AgentRunner } from '@/api/contract'
import type { MCPConnection } from '@/api/mcp-connections'
import type { Secret } from '@/api/secrets'
import type { SkillBundle } from '@/api/skill-bundles'
import {
  agentDraftProblems,
  agentVersionNote,
  createAgentRequestFromDraft,
  hasAgentDraftProblems,
  RUNNER_LABEL,
  updateAgentRequestFromDraft,
  type AgentDraft,
} from '@/calc/agent-draft'
import { EXAMPLE_INPUT_SCHEMA, EXAMPLE_OUTPUT_SCHEMA } from '@/calc/contract-schema'
import type { EnvironmentChoice } from '@/calc/environment-choices'
import { ENVIRONMENT_OWNER_LABEL } from '@/calc/environment-draft'
import { AlertBanner, BlockedAction, FieldError, FieldGrid, FieldShell, FormSection, reasonList } from '@/components/branded'
import { JsonEditor } from '@/components/shared/json-editor'
import { OpenInTab } from '@/components/shared/open-in-tab'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { SaveBar } from '@/components/shared/save-bar'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { useVersionedSave } from '@/hooks/use-versioned-save'
import { environmentPath, ROUTES } from '@/lib/routes'
import { ArtifactsEditor } from './artifacts-editor'
import { MCPConnectionsEditor } from './mcp-connections-editor'
import { SecretsEditor } from './secrets-editor'
import { SkillBundlesEditor } from './skill-bundles-editor'

export type AgentFormMode = 'create' | 'edit'

/** `/agents/new` and `/agents/:agentId/edit`, one form for both. `create`,
 *  `update` and `reload` are the one seam to the network, so a story fakes
 *  the whole flow with plain async functions. */
export function AgentForm({
  mode,
  agentId,
  baseVersion: initialBaseVersion,
  initialDraft,
  models,
  environments,
  skillBundles,
  connections,
  secrets,
  create = apiCreateAgent,
  update = apiUpdateAgent,
  reload = apiGetAgent,
  onSaved,
  onDiscard,
}: {
  mode: AgentFormMode
  agentId?: string
  /** Edit only: the version this draft was loaded from. */
  baseVersion?: number
  initialDraft: AgentDraft
  models: ConfiguredModel[]
  environments: EnvironmentChoice[]
  skillBundles: SkillBundle[]
  connections: MCPConnection[]
  secrets: Secret[]
  create?: typeof apiCreateAgent
  update?: typeof apiUpdateAgent
  reload?: typeof apiGetAgent
  onSaved: (agent: Agent) => void
  onDiscard: () => void
}) {
  const { draft, patchDraft, baseVersion, nameError, requestError, conflict, reloading, submitting, failureSlot, handleSave, handleReload } = useVersionedSave({
    initialDraft,
    initialBaseVersion,
    blocked: (current) => hasAgentDraftProblems(agentDraftProblems(current)),
    save: (current, base) => (mode === 'create' ? create(createAgentRequestFromDraft(current)) : update(agentId!, updateAgentRequestFromDraft(current, base!))),
    reload: () => reload(agentId!),
    reloadFailure: 'The agent could not be reloaded.',
    onSaved,
  })
  const [instructionsExpanded, setInstructionsExpanded] = useState(false)
  const [touched, setTouched] = useState<{ name?: boolean; instructions?: boolean }>({})

  const problems = agentDraftProblems(draft)
  const environment = environments.find((choice) => choice.environment.id === draft.environmentId)

  return (
    <div className="flex flex-col gap-6">
      <SaveBar>
        <Button type="button" variant="outline" onClick={onDiscard} disabled={submitting}>
          Discard
        </Button>
        <BlockedAction reason={reasonList(Object.values(problems))}>
          <Button type="button" onClick={() => void handleSave()} loading={submitting} loadingText={mode === 'create' ? 'Creating agent' : 'Saving'}>
            {mode === 'create' ? 'Create agent' : 'Save'}
          </Button>
        </BlockedAction>
        {mode === 'edit' && baseVersion !== undefined && <span className="text-meta text-fg-muted">{agentVersionNote(baseVersion)}</span>}
      </SaveBar>

      <div ref={failureSlot} className="mx-5 flex scroll-mt-40 flex-col gap-4 empty:hidden">
        {conflict && (
          <AlertBanner tone="danger" action={{ label: 'Use the latest version', onClick: () => void handleReload(), disabled: reloading }}>
            Someone saved this agent since you opened it. Your changes are kept; save them on top of the latest version, or discard them.
          </AlertBanner>
        )}
        {requestError && <RequestErrorCard message={requestError} />}
      </div>

      <div className="@container flex max-w-[1040px] flex-col">
        <FormSection label="Setup">
          <FieldGrid>
            <FieldShell span={1} label="Name" htmlFor="agent-name" required error={nameError ?? (touched.name ? problems.name : undefined)}>
              <Input
                id="agent-name"
                placeholder="release-notes"
                value={draft.name}
                onChange={(e) => patchDraft({ name: e.target.value })}
                onBlur={() => setTouched((t) => ({ ...t, name: true }))}
                disabled={submitting}
              />
            </FieldShell>
            <FieldShell span={1} label="Description" htmlFor="agent-description">
              <Input
                id="agent-description"
                placeholder="Drafts release notes from merged pull requests."
                value={draft.description}
                onChange={(e) => patchDraft({ description: e.target.value })}
                disabled={submitting}
              />
            </FieldShell>
            <FieldShell span={1} label="Model" htmlFor="agent-model" required>
              <div className="flex items-center gap-2">
                <Select value={draft.configuredModelId} onValueChange={(configuredModelId) => patchDraft({ configuredModelId })} disabled={submitting}>
                  <SelectTrigger id="agent-model" className="min-w-0 flex-1">
                    <SelectValue placeholder="Choose a model" />
                  </SelectTrigger>
                  <SelectContent>
                    {models.map((model) => (
                      <SelectItem key={model.id} value={model.id}>
                        {model.name}
                        <span className="font-mono text-fg-muted">{model.modelId}</span>
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {/* Configured models have a list and no page of their own. */}
                {draft.configuredModelId && <OpenInTab to={ROUTES.modelProviders} label="Open model providers" />}
              </div>
              {models.length === 0 && <p className="text-meta text-fg-muted">This organisation has no configured models yet. Add one under Model providers.</p>}
            </FieldShell>
            <FieldShell
              span={1}
              label="Max output tokens"
              htmlFor="agent-max-output-tokens"
              error={problems.maxOutputTokens}
              hint="Leave blank for the model's own limit."
            >
              <Input
                id="agent-max-output-tokens"
                inputMode="numeric"
                placeholder="4096"
                value={draft.maxOutputTokensText}
                onChange={(e) => patchDraft({ maxOutputTokensText: e.target.value })}
                disabled={submitting}
              />
            </FieldShell>
            <FieldShell label="Runner" htmlFor="agent-runner" hint={mode === 'edit' ? 'Existing sessions keep their original runner.' : undefined}>
              <Select value={draft.runner} onValueChange={(runner) => patchDraft({ runner: runner as AgentRunner })} disabled={submitting}>
                <SelectTrigger id="agent-runner">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.values(AgentRunner).map((runner) => (
                    <SelectItem key={runner} value={runner}>
                      {RUNNER_LABEL[runner]}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FieldShell>
            <FieldShell span={1} label="Environment" htmlFor="agent-environment" required>
              <div className="flex items-center gap-2">
                <Select
                  value={draft.environmentId}
                  onValueChange={(environmentId) =>
                    patchDraft({ environmentId, environmentVersionId: environments.find((choice) => choice.environment.id === environmentId)!.environment.currentVersion.id })
                  }
                  disabled={submitting}
                >
                  <SelectTrigger id="agent-environment" className="min-w-0 flex-1">
                    <SelectValue placeholder="Choose an environment" />
                  </SelectTrigger>
                  <SelectContent>
                    {environments.map(({ environment: candidate }) => (
                      <SelectItem key={candidate.id} value={candidate.id}>
                        {candidate.name}
                        <span className="text-fg-muted">{ENVIRONMENT_OWNER_LABEL[candidate.owner]}</span>
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {environment && <OpenInTab to={environmentPath(environment.environment.id)} label="Open environment" />}
              </div>
            </FieldShell>
            <FieldShell span={1} label="Environment version" htmlFor="agent-environment-version" hint="Sessions run on this version until the agent is edited.">
              <Select value={draft.environmentVersionId} onValueChange={(environmentVersionId) => patchDraft({ environmentVersionId })} disabled={submitting || !environment}>
                <SelectTrigger id="agent-environment-version">
                  <SelectValue placeholder="Choose an environment first" />
                </SelectTrigger>
                <SelectContent>
                  {environment?.versions
                    .slice()
                    .reverse()
                    .map((version) => (
                      <SelectItem key={version.id} value={version.id}>
                        {version.id === environment.environment.currentVersion.id ? `Version ${version.version}, current` : `Version ${version.version}`}
                      </SelectItem>
                    ))}
                </SelectContent>
              </Select>
            </FieldShell>
            <FieldShell span={1} label="Step limit" htmlFor="agent-max-steps" required error={problems.maxSteps} hint="Model steps one run may take.">
              <Input
                id="agent-max-steps"
                type="number"
                min={1}
                // A cleared field is 0 in the draft; shown blank, it can be emptied and retyped.
                value={draft.maxSteps || ''}
                onChange={(e) => patchDraft({ maxSteps: Number(e.target.value) })}
                disabled={submitting}
                aria-invalid={Boolean(problems.maxSteps)}
              />
            </FieldShell>
            <FieldShell span={1} label="Time limit" htmlFor="agent-timeout" required error={problems.timeoutMinutes} hint="Minutes one run may take.">
              <Input
                id="agent-timeout"
                type="number"
                min={1}
                value={draft.timeoutMinutes || ''}
                onChange={(e) => patchDraft({ timeoutMinutes: Number(e.target.value) })}
                disabled={submitting}
                aria-invalid={Boolean(problems.timeoutMinutes)}
              />
            </FieldShell>
          </FieldGrid>
        </FormSection>

        <FormSection
          label="Instructions"
          description="What the agent is told before every run."
          actions={
            <Button type="button" variant="ghost" size="sm" className="text-fg-muted" onClick={() => setInstructionsExpanded(true)}>
              <Maximize2 aria-hidden />
              Expand
            </Button>
          }
        >
          <div className="space-y-1">
            <Textarea
              aria-label="Instructions"
              variant="well"
              aria-invalid={Boolean(touched.instructions && problems.instructions)}
              rows={10}
              value={draft.instructions}
              onChange={(e) => patchDraft({ instructions: e.target.value })}
              onBlur={() => setTouched((t) => ({ ...t, instructions: true }))}
              disabled={submitting}
              spellCheck={false}
              className="min-h-[240px] rounded-md"
            />
            <FieldError>{touched.instructions ? problems.instructions : undefined}</FieldError>
          </div>
          <Dialog open={instructionsExpanded} onOpenChange={setInstructionsExpanded}>
            <DialogContent size="work" className="sm:max-w-[1100px]">
              <DialogHeader>
                <DialogTitle>Instructions</DialogTitle>
                <DialogDescription className="sr-only">The same text, with more room.</DialogDescription>
              </DialogHeader>
              <Textarea
                aria-label="Instructions, expanded"
                variant="well"
                value={draft.instructions}
                onChange={(e) => patchDraft({ instructions: e.target.value })}
                disabled={submitting}
                spellCheck={false}
                className="min-h-[70vh] rounded-md"
              />
            </DialogContent>
          </Dialog>
        </FormSection>

        <FormSection
          label="Contracts"
          description="JSON Schemas for what a run takes in and what it answers with. Leave the input schema blank for a run that takes no data."
          actions={
            <>
              <Button type="button" variant="ghost" size="sm" disabled={submitting} onClick={() => patchDraft({ inputSchemaText: JSON.stringify(EXAMPLE_INPUT_SCHEMA, null, 2) })}>
                Example input schema
              </Button>
              <Button type="button" variant="ghost" size="sm" disabled={submitting} onClick={() => patchDraft({ outputSchemaText: JSON.stringify(EXAMPLE_OUTPUT_SCHEMA, null, 2) })}>
                Example output schema
              </Button>
            </>
          }
        >
          <div className="grid grid-cols-1 gap-4 @[900px]:grid-cols-2">
            <FieldShell span={1} label="Input schema" htmlFor="agent-input-schema">
              <JsonEditor
                label="Input schema"
                value={draft.inputSchemaText}
                onChange={(text) => patchDraft({ inputSchemaText: text })}
                error={problems.inputSchema}
                disabled={submitting}
              />
            </FieldShell>
            <FieldShell span={1} label="Output schema" htmlFor="agent-output-schema" required>
              <JsonEditor
                label="Output schema"
                value={draft.outputSchemaText}
                onChange={(text) => patchDraft({ outputSchemaText: text })}
                error={problems.outputSchema}
                disabled={submitting}
              />
            </FieldShell>
          </div>
        </FormSection>

        <div className="grid grid-cols-1 @[900px]:grid-cols-2">
          <FormSection label="Skill bundles" description="Skills the agent can use, each at a pinned version." className="@[900px]:border-b-0">
            <SkillBundlesEditor rows={draft.skillBundles} onChange={(rows) => patchDraft({ skillBundles: rows })} bundles={skillBundles} disabled={submitting} />
            <FieldError>{problems.skillBundles}</FieldError>
          </FormSection>
          <FormSection label="MCP connections" description="Tool servers the agent may call." className="@[900px]:border-b-0">
            <MCPConnectionsEditor rows={draft.mcpConnections} onChange={(rows) => patchDraft({ mcpConnections: rows })} connections={connections} disabled={submitting} />
            <FieldError>{problems.mcpConnections}</FieldError>
          </FormSection>
        </div>

        <div className="grid grid-cols-1 border-t border-border-subtle @[900px]:grid-cols-2">
          <FormSection label="Environment secrets" description="Project secrets set as environment variables for the agent's tools." className="@[900px]:border-b-0">
            <SecretsEditor rows={draft.secrets} onChange={(rows) => patchDraft({ secrets: rows })} secrets={secrets} disabled={submitting} />
            <FieldError>{problems.secrets}</FieldError>
          </FormSection>
          <FormSection label="Artifacts" description="Files the agent publishes with its answer." className="@[900px]:border-b-0">
            <ArtifactsEditor rows={draft.artifacts} onChange={(rows) => patchDraft({ artifacts: rows })} disabled={submitting} />
            <FieldError>{problems.artifacts}</FieldError>
          </FormSection>
        </div>
      </div>
    </div>
  )
}
