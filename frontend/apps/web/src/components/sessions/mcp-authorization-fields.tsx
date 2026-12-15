import { RefreshCw } from 'lucide-react'
import { useId, useState } from 'react'
import { AlertBanner, FieldGrid, FieldShell, FormSection } from '@/components/branded'
import { MCPConnectionDrawer } from '@/components/mcp/mcp-connection-drawer'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { MCPAuthorizationState } from '@/hooks/use-mcp-authorizations'

const SESSION_DEFAULT = 'session-default'

export function MCPAuthorizationFields({ mcp, disabled }: {
  mcp: MCPAuthorizationState
  disabled: boolean
}) {
  const hintId = useId()
  const [connectionId, setConnectionId] = useState<string | null>(null)
  const hasFields = mcp.fields.length > 0
  if (!mcp.loading && !mcp.connectionsFailed && !mcp.missingConnection && !hasFields) return null

  const retry = { label: 'Try again', onClick: mcp.refresh, disabled }
  const hint = mcp.scope === 'session'
    ? 'These authorizations apply to every run in this session. You can override them for individual runs.'
    : 'Changes apply to this run only.'

  const fields = mcp.fields.map((field) => {
    const id = `mcp-${field.connectionId}`
    const label = field.connectionName
    if (field.lookupFailed) {
      return (
        <AlertBanner key={id} tone={mcp.blockers.length ? 'blocking' : 'info'} action={retry} className="col-span-2">
          Could not load authorizations for {label}.
          {!mcp.blockers.length && ' This run will use the session default.'}
        </AlertBanner>
      )
    }

    const errorId = `${id}-error`
    const unavailable = field.selectionUnavailable || field.defaultUnavailable
    const error = unavailable && (
      <span id={errorId} role="alert">
        The authorization for {label} is no longer available.
        {(!field.required || field.authorizations.length > 0) && ' Choose another authorization.'}
      </span>
    )
    const warningId = `${id}-warning`
    const warning = field.warning && <span id={warningId} role="status" className="text-warn">{field.warning}</span>
    const defaultLabel = field.defaultAuthorization
      ? `${field.defaultAuthorization.name} (session default)`
      : 'Session credentials'

    if (field.required && !field.authorizations.length) {
      return (
        <FieldShell key={id} label={label} required error={error}>
          <p className="text-body">No verified authorizations for this project.</p>
          <Button
            type="button"
            variant="link"
            className="self-start px-0"
            disabled={disabled}
            onClick={() => setConnectionId(field.connectionId)}
          >
            Manage authorizations
            <span className="sr-only"> for {field.connectionName}</span>
          </Button>
        </FieldShell>
      )
    }

    if (!field.authorizations.length && !field.selectionUnavailable) {
      return <FieldShell key={id} label={label} hint={warning}><p className="text-body">{defaultLabel}</p></FieldShell>
    }

    const value = field.selectedId ?? (field.required || field.selectionUnavailable ? '' : SESSION_DEFAULT)
    return (
      <FieldShell
        key={id}
        label={label}
        htmlFor={id}
        required={field.required}
        error={error}
        hint={warning}
      >
        <Select
          value={value}
          onValueChange={(next) => mcp.select(field.connectionId, next === SESSION_DEFAULT ? undefined : next)}
          disabled={disabled}
          required={field.required}
        >
          <SelectTrigger id={id} aria-describedby={unavailable ? errorId : warning ? warningId : hintId} aria-invalid={unavailable}>
            <SelectValue placeholder="Choose an authorization" />
          </SelectTrigger>
          <SelectContent>
            {!field.required && <SelectItem value={SESSION_DEFAULT}>{defaultLabel}</SelectItem>}
            {field.authorizations.map((item) => <SelectItem key={item.id} value={item.id}>{item.name}</SelectItem>)}
          </SelectContent>
        </Select>
      </FieldShell>
    )
  })

  return (
    <FormSection
      label="MCP authorizations"
      className={mcp.scope === 'run' ? 'border-b-0 p-0' : undefined}
      description={hasFields && <span id={hintId}>{hint}</span>}
      actions={mcp.fields.some((field) => !field.lookupFailed) && (
        <Button type="button" variant="ghost" size="sm" disabled={disabled} onClick={mcp.refresh}>
          <RefreshCw aria-hidden="true" /> Refresh
        </Button>
      )}
    >
      {mcp.loading && <p role="status" className="text-meta text-fg-muted">Loading MCP authorizations…</p>}
      {mcp.connectionsFailed && (
        <AlertBanner tone={mcp.blockers.length ? 'blocking' : 'info'} action={retry}>
          Could not load MCP connections.
          {!mcp.blockers.length && ' This run will use the session defaults.'}
        </AlertBanner>
      )}
      {mcp.missingConnection && (
        <RequestErrorCard
          message={`MCP connection "${mcp.missingConnection}" is unavailable.`}
          action={<Button type="button" variant="outline" size="sm" disabled={disabled} onClick={mcp.refresh}>Try again</Button>}
        />
      )}
      {hasFields && <FieldGrid className="max-w-[760px]">{fields}</FieldGrid>}
      <MCPConnectionDrawer
        connectionId={connectionId}
        onClose={() => {
          setConnectionId(null)
          mcp.refresh()
        }}
      />
    </FormSection>
  )
}
