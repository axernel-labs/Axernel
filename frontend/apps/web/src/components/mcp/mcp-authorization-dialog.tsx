import { useState } from 'react'
import { MCPAuthenticationType } from '@/api/contract'
import type { CreateMCPAuthorizationRequest, MCPAuthorization } from '@/api/mcp-authorizations'
import type { MCPConnection } from '@/api/mcp-connections'
import { FieldShell } from '@/components/branded'
import { DialogForm } from '@/components/shared/dialog-form'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { headerRows, headerRowsProblem, toHeaders } from '@/calc/header-rows'
import { missingSentence } from '@/calc/list-in-words'
import { HeaderFields } from './header-fields'

/** `null` is closed, `'new'` adds one, an authorization replaces its headers. */
export type AuthorizationTarget = null | 'new' | MCPAuthorization

/** A new authorization, or every header of an existing one replaced. OAuth
 *  takes only a name here: consent is the connect step. */
export function MCPAuthorizationDialog({
  connection,
  target,
  onOpenChange,
  onCreate,
  onReplaceHeaders,
}: {
  connection: MCPConnection
  target: AuthorizationTarget
  onOpenChange: (open: boolean) => void
  onCreate: (input: CreateMCPAuthorizationRequest) => Promise<void>
  onReplaceHeaders: (authorization: MCPAuthorization, headers: Record<string, string>) => Promise<void>
}) {
  return (
    <Dialog open={target !== null} onOpenChange={onOpenChange}>
      <DialogContent size="form">
        {target !== null && (
          <AuthorizationForm
            connection={connection}
            target={target}
            onCreate={onCreate}
            onReplaceHeaders={onReplaceHeaders}
            onCancel={() => onOpenChange(false)}
          />
        )}
      </DialogContent>
    </Dialog>
  )
}

function AuthorizationForm({
  connection,
  target: opened,
  onCreate,
  onReplaceHeaders,
  onCancel,
}: {
  connection: MCPConnection
  target: Exclude<AuthorizationTarget, null>
  onCreate: (input: CreateMCPAuthorizationRequest) => Promise<void>
  onReplaceHeaders: (authorization: MCPAuthorization, headers: Record<string, string>) => Promise<void>
  onCancel: () => void
}) {
  const [target] = useState(opened)
  const required = connection.authentication.headers?.requiredHeaders ?? []
  const takesHeaders = connection.authentication.type === MCPAuthenticationType.headers
  const [name, setName] = useState('')
  const [rows, setRows] = useState(() => headerRows(required))
  const replacing = target !== 'new'

  const problem = [replacing ? null : missingSentence('Enter', name.trim() ? [] : ['a name']), takesHeaders ? headerRowsProblem(rows, required) : null]
    .filter(Boolean)
    .join('. ')

  return (
    <DialogForm
      title={replacing ? `Replace headers of ${target.name}` : `New authorization for ${connection.name}`}
      description={replacing ? 'Enter all headers, including those you want to keep. Axernel replaces the saved headers before checking them.' : 'Stored for this project. Header values are never shown again.'}
      submitLabel={replacing ? 'Replace headers' : 'Create authorization'}
      problem={problem || null}
      onSubmit={() =>
        replacing ? onReplaceHeaders(target, toHeaders(rows)) : onCreate({ name: name.trim(), ...(takesHeaders ? { headers: toHeaders(rows) } : {}) })
      }
      onCancel={onCancel}
    >
      {!replacing && (
        <FieldShell label="Name" htmlFor="mcp-authorization-name" required>
          <Input id="mcp-authorization-name" placeholder="release bot" value={name} onChange={(event) => setName(event.target.value)} />
        </FieldShell>
      )}
      {takesHeaders && (
        <FieldShell label="Headers" required hint={required.length ? `The connection needs ${required.join(', ')}` : undefined}>
          <HeaderFields rows={rows} onChange={setRows} />
        </FieldShell>
      )}
    </DialogForm>
  )
}
