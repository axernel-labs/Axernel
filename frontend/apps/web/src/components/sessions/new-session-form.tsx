import { useRef, useState } from 'react'
import type { Agent } from '@/api/agents'
import type { ComputeProvider } from '@/api/compute-providers'
import type { PlatformFile } from '@/api/files'
import type { AttachmentInput, CreateRunRequest } from '@/api/runs'
import type { CreateSessionRequest } from '@/api/sessions'
import { DEFAULT_PROVIDER, sessionRequest } from '@/calc/session-draft'
import { FieldGrid, FieldShell, FormSection } from '@/components/branded'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useRunInput } from '@/hooks/use-run-input'
import { AgentPicker } from './agent-picker'
import { AttachmentsPicker } from './attachments-picker'
import { ComputeFields, OTHER_PROVIDER } from './compute-fields'
import { RunInputEditor } from './run-input-editor'

/** The first run's input box, keyed by agent so each agent's box opens on its
 *  own input schema. */
function FirstRun({
  agent,
  submitting,
  uploading,
  error,
  onSend,
}: {
  agent: Agent
  submitting: boolean
  uploading: boolean
  error: string | null
  onSend: (data: unknown) => void
}) {
  const input = useRunInput(agent.currentVersion.spec.inputSchema)
  return (
    <div className="flex flex-col rounded-lg border border-border-subtle pt-2">
      <FormSection label="First run" state={`${agent.name}, version ${agent.currentVersion.version}`}>
        <RunInputEditor input={input} disabled={submitting} />
        {error && <RequestErrorCard message={error} />}
      </FormSection>
      <div className="flex items-center justify-between gap-3 px-5 pb-5 pt-4">
        <span className="text-meta text-fg-muted">Creates the session, then starts its first run.</span>
        <Button
          type="button"
          loading={submitting}
          loadingText="Starting"
          disabled={uploading}
          onClick={() => {
            const checked = input.attempt()
            if (checked.ok) onSend(checked.value)
          }}
        >
          Start session
        </Button>
      </div>
    </div>
  )
}

/**
 * Pick an agent, say where the session runs and which files every run can
 * read, write the first input, start. `start` is the one seam to the
 * network, so a story fakes the whole flow with a plain async function; it
 * throws the platform's refusal, which is shown above Start.
 */
export function NewSessionForm({
  agents,
  files,
  providers,
  initialAgentId,
  onUploadFile,
  start,
}: {
  agents: Agent[]
  files: PlatformFile[]
  /** The compute providers this browser knows; the API cannot list them. */
  providers: ComputeProvider[]
  initialAgentId?: string
  onUploadFile: (file: File) => Promise<PlatformFile>
  start: (session: CreateSessionRequest, firstRun: CreateRunRequest['input']) => Promise<void>
}) {
  const [agentId, setAgentId] = useState(agents.find((agent) => agent.id === initialAgentId)?.id ?? agents[0].id)
  const agent = agents.find((candidate) => candidate.id === agentId)!
  const [name, setName] = useState('')
  const [providerChoice, setProviderChoice] = useState(DEFAULT_PROVIDER)
  const [otherProviderId, setOtherProviderId] = useState('')
  const [idleTimeout, setIdleTimeout] = useState('')
  const [checkpointEnabled, setCheckpointEnabled] = useState(true)
  const [attachments, setAttachments] = useState<AttachmentInput[]>([])
  const [errors, setErrors] = useState<{ computeProviderId?: string; idleTimeout?: string }>({})
  const [requestError, setRequestError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [uploading, setUploading] = useState(false)
  const submittingRef = useRef(false)

  async function send(data: unknown) {
    if (submittingRef.current) return
    const check = sessionRequest({
      name,
      agentVersionId: agent.currentVersion.id,
      computeProviderId: providerChoice === OTHER_PROVIDER ? otherProviderId : providerChoice,
      idleTimeout,
      checkpointEnabled,
      attachments,
    })
    setErrors(check.ok ? {} : check.errors)
    if (!check.ok) return
    submittingRef.current = true
    setSubmitting(true)
    setRequestError(null)
    try {
      await start(check.request, { data })
    } catch (error) {
      setRequestError((error as Error).message)
    } finally {
      submittingRef.current = false
      setSubmitting(false)
    }
  }

  return (
    <div className="flex max-w-[1000px] flex-col">
      <FormSection label="Session">
        <FieldGrid className="max-w-[760px]">
          <AgentPicker agents={agents} value={agentId} onChange={setAgentId} disabled={submitting} />
          <FieldShell label="Name" htmlFor="new-session-name" hint="Shown in the sessions list. Left blank, one is made up.">
            <Input id="new-session-name" placeholder="Capital cities research" value={name} onChange={(event) => setName(event.target.value)} disabled={submitting} />
          </FieldShell>
        </FieldGrid>
      </FormSection>

      <FormSection label="Compute">
        <FieldGrid className="max-w-[760px]">
          <ComputeFields
            providers={providers}
            choice={providerChoice}
            onChoiceChange={setProviderChoice}
            otherId={otherProviderId}
            onOtherIdChange={setOtherProviderId}
            idleTimeout={idleTimeout}
            onIdleTimeoutChange={setIdleTimeout}
            checkpointEnabled={checkpointEnabled}
            onCheckpointChange={setCheckpointEnabled}
            errors={errors}
            disabled={submitting}
          />
        </FieldGrid>
      </FormSection>

      <FormSection label="Files">
        <div className="max-w-[760px]">
          <AttachmentsPicker
            label="Files for every run"
            hint="Fixed when the session is created. A single run can be handed more."
            files={files}
            value={attachments}
            onChange={setAttachments}
            onUpload={onUploadFile}
            onUploadingChange={setUploading}
            disabled={submitting}
          />
        </div>
      </FormSection>

      <div className="max-w-[860px] px-5 py-6">
        <FirstRun key={agent.id} agent={agent} submitting={submitting} uploading={uploading} error={requestError} onSend={(data) => void send(data)} />
      </div>
    </div>
  )
}
