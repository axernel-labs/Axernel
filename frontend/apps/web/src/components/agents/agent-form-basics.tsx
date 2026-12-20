import { useCallback } from 'react'
import { X } from 'lucide-react'
import type { ConfiguredModel } from '@/api/configured-models'
import type { MCPConnection } from '@/api/mcp-connections'
import type { SkillBundle } from '@/api/skill-bundles'
import { mcpToolsSummary, NEW_MCP_CONNECTION } from '@/calc/agent-draft'
import { FieldError, FieldGrid, FieldShell } from '@/components/branded'
import { OpenInTab } from '@/components/shared/open-in-tab'
import { SplitSection } from '@/components/split-screen'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { mcpConnectionPath, ROUTES } from '@/lib/routes'
import { LimitFields, MaxOutputTokensField, ModelField, NameField, type AgentFields } from './agent-form-fields'
import { ArtifactsEditor } from './artifacts-editor'
import { ListEditor } from './list-editor'
import { SchemaFieldsEditor } from './schema-fields-editor'
import { SkillBundlesEditor } from './skill-bundles-editor'

/** The agent as a job: what it does, what it takes, what it returns, and
 *  what it can use. Every field here is also in Advanced, which has the rest. */
export function AgentFormBasics({ fields, models, connections, skillBundles, onOpenAdvanced }: { fields: AgentFields; models: ConfiguredModel[]; connections: MCPConnection[]; skillBundles: SkillBundle[]; onOpenAdvanced: () => void }) {
  const { draft, patch, problems, touched, onTouch, onSchemaRowsProblem, disabled } = fields
  const onInputProblem = useCallback((problem: string | undefined) => onSchemaRowsProblem('input', problem), [onSchemaRowsProblem])
  const onOutputProblem = useCallback((problem: string | undefined) => onSchemaRowsProblem('output', problem), [onSchemaRowsProblem])
  return (
    <>
      <SplitSection title="Agent">
        <NameField {...fields} />
        <FieldShell label="Instructions" htmlFor="agent-instructions" required error={touched.instructions ? problems.instructions : undefined}>
          <Textarea
            id="agent-instructions"
            rows={7}
            placeholder="Read the merged pull requests and write release notes for customers."
            value={draft.instructions}
            onChange={(event) => patch({ instructions: event.target.value })}
            onBlur={() => onTouch('instructions')}
            disabled={disabled}
          />
        </FieldShell>
        <ModelField {...fields} models={models} />
      </SplitSection>
      <SplitSection title="Input" hint="Each field appears on the run form.">
        <SchemaFieldsEditor text={draft.inputSchemaText} onChange={(inputSchemaText) => patch({ inputSchemaText })} blankWhenEmpty onOpenAdvanced={onOpenAdvanced} onProblemChange={onInputProblem} disabled={disabled} />
      </SplitSection>
      <SplitSection title="Output" hint="Define the fields the agent must return.">
        <SchemaFieldsEditor text={draft.outputSchemaText} onChange={(outputSchemaText) => patch({ outputSchemaText })} blankWhenEmpty={false} onOpenAdvanced={onOpenAdvanced} onProblemChange={onOutputProblem} disabled={disabled} />
      </SplitSection>
      <SplitSection title="Tools" hint="Choose which MCP connections the agent can use.">
        <ConnectionList fields={fields} connections={connections} />
      </SplitSection>
      <SplitSection title="Skills" hint="Know-how the agent loads when a task calls for it.">
        <SkillBundlesEditor rows={draft.skillBundles} onChange={(rows) => patch({ skillBundles: rows })} bundles={skillBundles} disabled={disabled} />
        <FieldError>{problems.skillBundles}</FieldError>
      </SplitSection>
      <SplitSection title="Artifacts" hint="Files the agent publishes with its answer.">
        <ArtifactsEditor rows={draft.artifacts} onChange={(artifacts) => patch({ artifacts })} disabled={disabled} />
        <FieldError>{problems.artifacts}</FieldError>
      </SplitSection>
      <SplitSection title="Limits">
        <FieldGrid>
          <LimitFields {...fields} />
          <MaxOutputTokensField {...fields} models={models} />
        </FieldGrid>
      </SplitSection>
      <p className="text-meta text-fg-muted">
        The description, environment and secrets are in{' '}
        <button type="button" className="underline underline-offset-3 hover:text-foreground" onClick={onOpenAdvanced}>
          Advanced
        </button>
        .
      </p>
    </>
  )
}

function ConnectionList({ fields: { draft, patch, problems, disabled }, connections }: { fields: AgentFields; connections: MCPConnection[] }) {
  const rows = draft.mcpConnections
  const remaining = connections.filter(({ name }) => !rows.some((row) => row.connectionName === name))
  if (connections.length === 0) {
    return (
      <ListEditor addLabel="" onAdd={() => {}} available={false} missing={{ text: 'This organisation has no MCP connections yet.', to: ROUTES.mcpConnections, linkLabel: 'Add one' }}>
        {null}
      </ListEditor>
    )
  }
  return (
    <div className="flex flex-col gap-2.5">
      {rows.length > 0 && (
        <ul className="rounded-lg border border-border">
          {rows.map((row, index) => {
            const connection = connections.find(({ name }) => name === row.connectionName)
            return (
              <li key={index} className="flex items-center gap-3 border-b border-border-subtle py-1.5 pl-3.5 pr-1.5 last:border-b-0">
                <span className="min-w-0 flex-1 truncate text-body">
                  <span className="font-medium">{row.connectionName || 'No connection chosen'}</span>
                  <span className="ml-2 text-meta text-fg-muted">{mcpToolsSummary(row)}</span>
                </span>
                {connection && <OpenInTab to={mcpConnectionPath(connection.id)} label={`Open ${connection.name}`} />}
                <Button type="button" variant="ghost" size="icon" aria-label={`Remove ${row.connectionName}`} disabled={disabled} onClick={() => patch({ mcpConnections: rows.filter((_, at) => at !== index) })}>
                  <X />
                </Button>
              </li>
            )
          })}
        </ul>
      )}
      {remaining.length > 0 && (
        // Keyed on what is left so the trigger returns to its placeholder after each pick.
        <Select key={remaining.length} disabled={disabled} onValueChange={(connectionName) => patch({ mcpConnections: [...rows, { ...NEW_MCP_CONNECTION, connectionName }] })}>
          <SelectTrigger aria-label="Add an MCP connection" className="w-full">
            <SelectValue placeholder="Add an MCP connection" />
          </SelectTrigger>
          <SelectContent>
            {remaining.map(({ id, name }) => (
              <SelectItem key={id} value={name}>
                {name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      )}
      <FieldError>{problems.mcpConnections}</FieldError>
    </div>
  )
}
