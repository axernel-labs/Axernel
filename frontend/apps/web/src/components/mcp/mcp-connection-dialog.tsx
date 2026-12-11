import { useState } from 'react'
import { MCPAuthenticationType } from '@/api/contract'
import type { CreateMCPConnectionRequest } from '@/api/mcp-connections'
import { FieldGrid, FieldShell } from '@/components/branded'
import { DialogForm, DialogGroup } from '@/components/shared/dialog-form'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { PasswordInput } from '@/components/ui/password-input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { emptyMCPConnectionDraft, mcpConnectionProblem, toCreateMCPConnection, type MCPConnectionDraft } from '@/calc/mcp-connection-draft'
import { AUTHENTICATION_LABEL } from './labels'

type TextField = Exclude<keyof MCPConnectionDraft, 'authentication'>

export function MCPConnectionDialog({
  open,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSubmit: (input: CreateMCPConnectionRequest) => Promise<void>
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="form">
        <MCPConnectionForm onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  )
}

function MCPConnectionForm({ onSubmit, onCancel }: { onSubmit: (input: CreateMCPConnectionRequest) => Promise<void>; onCancel: () => void }) {
  const [draft, setDraft] = useState(emptyMCPConnectionDraft)
  const text = (field: TextField) => ({
    id: `mcp-connection-${field}`,
    value: draft[field],
    onChange: (event: { target: { value: string } }) => setDraft({ ...draft, [field]: event.target.value }),
  })

  return (
    <DialogForm
      title="New MCP connection"
      submitLabel="Create MCP connection"
      problem={mcpConnectionProblem(draft)}
      onSubmit={() => onSubmit(toCreateMCPConnection(draft))}
      onCancel={onCancel}
    >
      <FieldShell label="Name" htmlFor="mcp-connection-name" required hint="Agents name the connection by it">
        <Input placeholder="linear" {...text('name')} />
      </FieldShell>
      <FieldShell label="Description" htmlFor="mcp-connection-description">
        <Input placeholder="Issue tracker" {...text('description')} />
      </FieldShell>
      <FieldShell label="Endpoint URL" htmlFor="mcp-connection-endpointUrl" required hint="Streamable HTTP">
        <Input className="font-mono" placeholder="https://mcp.linear.app/mcp" {...text('endpointUrl')} />
      </FieldShell>
      <FieldShell label="Authentication" htmlFor="mcp-connection-authentication" required>
        <Select value={draft.authentication} onValueChange={(authentication) => setDraft({ ...draft, authentication: authentication as MCPAuthenticationType })}>
          <SelectTrigger id="mcp-connection-authentication">
            <SelectValue placeholder="Choose one" />
          </SelectTrigger>
          <SelectContent>
            {Object.values(MCPAuthenticationType).map((type) => (
              <SelectItem key={type} value={type}>
                {AUTHENTICATION_LABEL[type]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </FieldShell>
      {draft.authentication === MCPAuthenticationType.headers && (
        <FieldShell label="Header names" htmlFor="mcp-connection-requiredHeaders" required hint="Separated by commas. Each project's authorization supplies the values.">
          <Input className="font-mono" placeholder="Authorization, X-Team-Id" {...text('requiredHeaders')} />
        </FieldShell>
      )}
      {draft.authentication === MCPAuthenticationType.oauth && (
        <DialogGroup label="OAuth application" description="Leave blank to use what the server advertises.">
          <FieldGrid>
            <FieldShell span={1} label="Client id" htmlFor="mcp-connection-oauthClientId">
              <Input className="font-mono" placeholder="axernel-console" {...text('oauthClientId')} />
            </FieldShell>
            <FieldShell span={1} label="Client secret" htmlFor="mcp-connection-oauthClientSecret" hint="Stored, never shown again">
              <PasswordInput autoComplete="off" {...text('oauthClientSecret')} />
            </FieldShell>
          </FieldGrid>
          <FieldShell label="Authorization URL" htmlFor="mcp-connection-oauthAuthorizationUrl">
            <Input className="font-mono" placeholder="https://example.com/oauth/authorize" {...text('oauthAuthorizationUrl')} />
          </FieldShell>
          <FieldShell label="Token URL" htmlFor="mcp-connection-oauthTokenUrl">
            <Input className="font-mono" placeholder="https://example.com/oauth/token" {...text('oauthTokenUrl')} />
          </FieldShell>
          <FieldShell label="Scopes" htmlFor="mcp-connection-oauthScopes" hint="Separated by spaces">
            <Input className="font-mono" placeholder="read write" {...text('oauthScopes')} />
          </FieldShell>
        </DialogGroup>
      )}
    </DialogForm>
  )
}
