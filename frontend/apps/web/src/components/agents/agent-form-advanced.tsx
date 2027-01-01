import { useState } from 'react'
import { Maximize2 } from 'lucide-react'
import type { ConfiguredModel } from '@/api/configured-models'
import { type AgentBuiltinTools as BuiltinTool, AgentHarness } from '@/api/contract'
import type { MCPConnection } from '@/api/mcp-connections'
import type { Secret } from '@/api/secrets'
import type { SkillBundle } from '@/api/skill-bundles'
import { BUILTIN_TOOL_LABEL, BUILTIN_TOOLS, HARNESS_LABEL } from '@/calc/agent-draft'
import { EXAMPLE_INPUT_SCHEMA, EXAMPLE_OUTPUT_SCHEMA } from '@/calc/contract-schema'
import type { EnvironmentChoice } from '@/calc/environment-choices'
import { ENVIRONMENT_OWNER_LABEL } from '@/calc/environment-draft'
import { parseJsonText } from '@/calc/json-tokens'
import { FieldError, FieldGrid, FieldShell, SectionHeader } from '@/components/branded'
import { JsonEditor } from '@/components/shared/json-editor'
import { OpenInTab } from '@/components/shared/open-in-tab'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { environmentPath } from '@/lib/routes'
import { LimitFields, MaxOutputTokensField, ModelField, NameField, type AgentFields } from './agent-form-fields'
import { ArtifactsEditor } from './artifacts-editor'
import { MCPConnectionsEditor } from './mcp-connections-editor'
import { SecretsEditor } from './secrets-editor'
import { SkillBundlesEditor } from './skill-bundles-editor'

const SECTION = 'border-t border-border-subtle py-6.5 first:border-t-0'

export type AgentFormResources = { models: ConfiguredModel[]; environments: EnvironmentChoice[]; skillBundles: SkillBundle[]; connections: MCPConnection[]; secrets: Secret[] }

/** Every field an agent version has, in the platform's own words. */
export function AgentFormAdvanced({ fields, models, environments, skillBundles, connections, secrets, editing }: AgentFormResources & { fields: AgentFields; editing: boolean }) {
  const { draft, patch, problems, disabled } = fields
  return (
    <>
      <section className={SECTION}>
        <SectionHeader title="Name and description" />
        <FieldGrid>
          <NameField {...fields} span={1} />
          <FieldShell span={1} label="Description" htmlFor="agent-description">
            <Input id="agent-description" placeholder="Drafts release notes from merged pull requests." value={draft.description} onChange={(event) => patch({ description: event.target.value })} disabled={disabled} />
          </FieldShell>
        </FieldGrid>
      </section>
      <section className={SECTION}>
        <SectionHeader title="Model and runtime" hint="Sessions stay on the version they started with." />
        <RuntimeFields fields={fields} models={models} environments={environments} editing={editing} />
      </section>
      <section className={SECTION}>
        <InstructionsField {...fields} />
      </section>
      <section className={SECTION}>
        <SectionHeader title="Schemas" hint="Use JSON Schema to define inputs and outputs. Leave the input schema blank to accept any JSON value." />
        <div className="grid grid-cols-1 items-start gap-4 min-[1400px]:grid-cols-2">
          <SchemaField label="Input schema" text={draft.inputSchemaText} example={EXAMPLE_INPUT_SCHEMA} onChange={(inputSchemaText) => patch({ inputSchemaText })} error={problems.inputSchema} disabled={disabled} />
          <SchemaField label="Output schema" text={draft.outputSchemaText} example={EXAMPLE_OUTPUT_SCHEMA} onChange={(outputSchemaText) => patch({ outputSchemaText })} error={problems.outputSchema} disabled={disabled} />
        </div>
      </section>
      <section className={SECTION}>
        <BuiltinToolsField {...fields} />
      </section>
      <section className={SECTION}>
        <SectionHeader title="MCP connections" hint="Tool servers the agent may call." />
        <MCPConnectionsEditor rows={draft.mcpConnections} onChange={(mcpConnections) => patch({ mcpConnections })} connections={connections} disabled={disabled} />
        <FieldError>{problems.mcpConnections}</FieldError>
      </section>
      <section className={SECTION}>
        <SectionHeader title="Skills" hint="Choose a version for each skill." />
        <SkillBundlesEditor rows={draft.skillBundles} onChange={(rows) => patch({ skillBundles: rows })} bundles={skillBundles} disabled={disabled} />
        <FieldError>{problems.skillBundles}</FieldError>
      </section>
      <section className={SECTION}>
        <SectionHeader title="Environment secrets" hint="Project secrets set as environment variables for the agent's tools." />
        <SecretsEditor rows={draft.secrets} onChange={(rows) => patch({ secrets: rows })} secrets={secrets} disabled={disabled} />
        <FieldError>{problems.secrets}</FieldError>
      </section>
      <section className={SECTION}>
        <SectionHeader title="Artifacts" hint="Files the agent publishes with its answer." />
        <ArtifactsEditor {...fields} />
      </section>
    </>
  )
}

function BuiltinToolsField({ draft, patch, disabled }: AgentFields) {
  const selected = draft.builtinTools ?? BUILTIN_TOOLS
  const hint =
    draft.builtinTools === undefined
      ? 'Using runner defaults. Change a selection to save a specific set of tools.'
      : 'Only checked tools are enabled. MCP connections are configured separately.'

  function setToolEnabled(tool: BuiltinTool, enabled: boolean) {
    const builtinTools = BUILTIN_TOOLS.filter((item) => {
      if (item === tool) return enabled
      return selected.includes(item)
    })
    patch({ builtinTools })
  }

  return (
    <fieldset>
      <legend className="sr-only">Built-in tools</legend>
      <SectionHeader title="Built-in tools" hint={hint} />
      <div className="grid gap-3 sm:grid-cols-2">
        {BUILTIN_TOOLS.map((tool) => (
          <label key={tool} className="flex items-center gap-2 text-body">
            <Checkbox
              checked={selected.includes(tool)}
              disabled={disabled}
              onCheckedChange={(checked) => setToolEnabled(tool, checked)}
            />
            {BUILTIN_TOOL_LABEL[tool]}
          </label>
        ))}
      </div>
      <p className="mt-3 text-meta text-fg-muted">Shell commands can still change files when file writing and editing are disabled.</p>
    </fieldset>
  )
}

function RuntimeFields({ fields, models, environments, editing }: { fields: AgentFields; models: ConfiguredModel[]; environments: EnvironmentChoice[]; editing: boolean }) {
  const { draft, patch, problems, disabled } = fields
  const chosen = environments.find(({ environment }) => environment.id === draft.environmentId)

  function chooseEnvironment(environmentId: string) {
    const { environment } = environments.find((choice) => choice.environment.id === environmentId)!
    patch({ environmentId, environmentVersionId: environment.currentVersion.id })
  }

  return (
    <FieldGrid>
      <ModelField {...fields} models={models} span={1} />
      <MaxOutputTokensField {...fields} models={models} />
      <FieldShell label="Harness" htmlFor="agent-harness" hint={editing && 'Existing sessions keep their original harness.'}>
        <Select value={draft.harness} onValueChange={(harness) => patch({ harness: harness as AgentHarness })} disabled={disabled}>
          <SelectTrigger id="agent-harness">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {Object.values(AgentHarness).map((harness) => (
              <SelectItem key={harness} value={harness}>
                {HARNESS_LABEL[harness]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </FieldShell>
      <FieldShell span={1} label="Environment" htmlFor="agent-environment" required error={problems.environmentVersionId}>
        <div className="flex items-center gap-2">
          <Select value={draft.environmentId} onValueChange={chooseEnvironment} disabled={disabled}>
            <SelectTrigger id="agent-environment" className="min-w-0 flex-1">
              <SelectValue placeholder="Choose an environment" />
            </SelectTrigger>
            <SelectContent>
              {environments.map(({ environment }) => (
                <SelectItem key={environment.id} value={environment.id}>
                  {environment.name}
                  <span className="text-fg-muted">{ENVIRONMENT_OWNER_LABEL[environment.owner]}</span>
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {chosen && <OpenInTab to={environmentPath(chosen.environment.id)} label="Open environment" />}
        </div>
      </FieldShell>
      <FieldShell span={1} label="Environment version" htmlFor="agent-environment-version" hint="New environment versions won’t apply automatically.">
        <Select value={draft.environmentVersionId} onValueChange={(environmentVersionId) => patch({ environmentVersionId })} disabled={disabled || !chosen}>
          <SelectTrigger id="agent-environment-version">
            <SelectValue placeholder="Choose an environment first" />
          </SelectTrigger>
          <SelectContent>
            {chosen?.versions
              .slice()
              .reverse()
              .map((version) => (
                <SelectItem key={version.id} value={version.id}>
                  {version.id === chosen.environment.currentVersion.id ? `Version ${version.version}, current` : `Version ${version.version}`}
                </SelectItem>
              ))}
          </SelectContent>
        </Select>
      </FieldShell>
      <LimitFields {...fields} />
    </FieldGrid>
  )
}

function InstructionsField({ draft, patch, problems, touched, onTouch, disabled }: AgentFields) {
  const [expanded, setExpanded] = useState(false)
  return (
    <>
      <SectionHeader
        title="Instructions"
        hint="What the agent is told before every run."
        actions={
          <Button type="button" variant="ghost" size="sm" className="text-fg-muted" onClick={() => setExpanded(true)}>
            <Maximize2 aria-hidden />
            Expand
          </Button>
        }
      />
      <Textarea
        aria-label="Instructions"
        variant="well"
        aria-invalid={Boolean(touched.instructions && problems.instructions)}
        rows={10}
        value={draft.instructions}
        onChange={(event) => patch({ instructions: event.target.value })}
        onBlur={() => onTouch('instructions')}
        disabled={disabled}
        spellCheck={false}
        className="min-h-[240px] rounded-md"
      />
      <FieldError>{touched.instructions ? problems.instructions : undefined}</FieldError>
      <Dialog open={expanded} onOpenChange={setExpanded}>
        <DialogContent size="work" className="sm:max-w-[1100px]">
          <DialogHeader>
            <DialogTitle>Instructions</DialogTitle>
            <DialogDescription className="sr-only">Changes also appear in the main form.</DialogDescription>
          </DialogHeader>
          <Textarea
            aria-label="Instructions, expanded"
            variant="well"
            value={draft.instructions}
            onChange={(event) => patch({ instructions: event.target.value })}
            disabled={disabled}
            spellCheck={false}
            className="min-h-[70vh] rounded-md"
          />
        </DialogContent>
      </Dialog>
    </>
  )
}

function SchemaField({ label, text, example, onChange, error, disabled }: { label: string; text: string; example: object; onChange: (text: string) => void; error?: string; disabled: boolean }) {
  const parsed = parseJsonText(text)
  return (
    <div className="min-w-0">
      <div className="mb-1 flex items-center justify-between gap-2">
        <span className="text-body font-medium">{label}</span>
        <span className="flex gap-1">
          <Button type="button" variant="ghost" size="sm" disabled={disabled} aria-label={`Example ${label.toLowerCase()}`} onClick={() => onChange(JSON.stringify(example, null, 2))}>
            Example
          </Button>
          <Button type="button" variant="ghost" size="sm" disabled={disabled || !parsed.ok} aria-label={`Format ${label.toLowerCase()}`} onClick={() => parsed.ok && onChange(JSON.stringify(parsed.value, null, 2))}>
            Format
          </Button>
        </span>
      </div>
      <JsonEditor label={label} value={text} onChange={onChange} error={error} disabled={disabled} />
    </div>
  )
}
