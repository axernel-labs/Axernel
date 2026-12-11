import { useState } from 'react'
import {
  createEnvironment as apiCreateEnvironment,
  getEnvironment as apiGetEnvironment,
  updateEnvironment as apiUpdateEnvironment,
  type Environment,
} from '@/api/environments'
import {
  createEnvironmentRequestFromDraft,
  environmentDraftProblems,
  hasEnvironmentDraftProblems,
  updateEnvironmentRequestFromDraft,
  type EnvironmentDraft,
} from '@/calc/environment-draft'
import { AlertBanner, BlockedAction, FieldError, FieldGrid, FieldShell, FormSection, KeyValueRows, reasonList } from '@/components/branded'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { SaveBar } from '@/components/shared/save-bar'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useVersionedSave } from '@/hooks/use-versioned-save'

export type EnvironmentFormMode = 'create' | 'edit'

/** `/environments/new` and `/environments/:environmentId/edit`. `create`,
 *  `update` and `reload` are the seam to the network, so a story fakes them. */
export function EnvironmentForm({
  mode,
  environmentId,
  baseVersion: initialBaseVersion,
  initialDraft,
  create = apiCreateEnvironment,
  update = apiUpdateEnvironment,
  reload = apiGetEnvironment,
  onSaved,
  onDiscard,
}: {
  mode: EnvironmentFormMode
  environmentId?: string
  /** Edit only: the version this draft was loaded from. */
  baseVersion?: number
  initialDraft: EnvironmentDraft
  create?: typeof apiCreateEnvironment
  update?: typeof apiUpdateEnvironment
  reload?: typeof apiGetEnvironment
  onSaved: (environment: Environment) => void
  onDiscard: () => void
}) {
  const { draft, patchDraft, baseVersion, nameError, requestError, conflict, reloading, submitting, failureSlot, handleSave, handleReload } = useVersionedSave({
    initialDraft,
    initialBaseVersion,
    blocked: (current) => hasEnvironmentDraftProblems(environmentDraftProblems(current)),
    save: (current, base) =>
      mode === 'create' ? create(createEnvironmentRequestFromDraft(current)) : update(environmentId!, updateEnvironmentRequestFromDraft(current, base!)),
    reload: () => reload(environmentId!),
    reloadFailure: 'The environment could not be reloaded.',
    onSaved,
  })
  const [touched, setTouched] = useState<{ name?: boolean; image?: boolean }>({})

  const problems = environmentDraftProblems(draft)

  return (
    <div className="flex flex-col gap-6">
      <SaveBar>
        <Button type="button" variant="outline" onClick={onDiscard} disabled={submitting}>
          Discard
        </Button>
        <BlockedAction reason={reasonList(Object.values(problems))}>
          <Button type="button" onClick={() => void handleSave()} loading={submitting} loadingText={mode === 'create' ? 'Creating environment' : 'Saving'}>
            {mode === 'create' ? 'Create environment' : 'Save'}
          </Button>
        </BlockedAction>
        {mode === 'edit' && baseVersion !== undefined && (
          <span className="text-meta text-fg-muted">{`A change to the image, resources, variables or tools saves version ${baseVersion + 1}. Agents keep the version they pinned.`}</span>
        )}
      </SaveBar>

      <div ref={failureSlot} className="mx-5 flex scroll-mt-40 flex-col gap-4 empty:hidden">
        {conflict && (
          <AlertBanner tone="danger" action={{ label: 'Use the latest version', onClick: () => void handleReload(), disabled: reloading }}>
            Someone saved this environment since you opened it. Your changes are kept; save them on top of the latest version, or discard them.
          </AlertBanner>
        )}
        {requestError && <RequestErrorCard message={requestError} />}
      </div>

      <div className="flex max-w-[720px] flex-col">
        <FormSection label="Environment">
          <FieldGrid>
            <FieldShell span={1} label="Name" htmlFor="environment-name" required error={nameError ?? (touched.name ? problems.name : undefined)}>
              <Input
                id="environment-name"
                placeholder="python-data"
                value={draft.name}
                onChange={(e) => patchDraft({ name: e.target.value })}
                onBlur={() => setTouched((t) => ({ ...t, name: true }))}
                disabled={submitting}
              />
            </FieldShell>
            <FieldShell span={1} label="Description" htmlFor="environment-description">
              <Input
                id="environment-description"
                placeholder="Python 3.13 with pandas and uv."
                value={draft.description}
                onChange={(e) => patchDraft({ description: e.target.value })}
                disabled={submitting}
              />
            </FieldShell>
            <FieldShell label="Image" htmlFor="environment-image" required error={touched.image ? problems.image : undefined} hint="A container image the compute provider can pull. Use a digest (image@sha256:…) so a pushed update is picked up: a tag can stay cached.">
              <Input
                id="environment-image"
                className="font-mono"
                placeholder="ghcr.io/acme/python:3.13"
                value={draft.image}
                onChange={(e) => patchDraft({ image: e.target.value })}
                onBlur={() => setTouched((t) => ({ ...t, image: true }))}
                disabled={submitting}
              />
            </FieldShell>
            <FieldShell span={1} label="CPU" htmlFor="environment-cpu" required error={problems.cpu} hint="Whole cores.">
              <Input id="environment-cpu" type="number" min={1} value={draft.cpu || ''} onChange={(e) => patchDraft({ cpu: Number(e.target.value) })} disabled={submitting} aria-invalid={Boolean(problems.cpu)} />
            </FieldShell>
            <FieldShell span={1} label="Memory" htmlFor="environment-memory" required error={problems.memoryMiB} hint="MiB. 2048 is 2 GiB.">
              <Input
                id="environment-memory"
                type="number"
                min={1}
                // A cleared field is 0 in the draft; shown blank, it can be emptied and retyped.
                value={draft.memoryMiB || ''}
                onChange={(e) => patchDraft({ memoryMiB: Number(e.target.value) })}
                disabled={submitting}
                aria-invalid={Boolean(problems.memoryMiB)}
              />
            </FieldShell>
          </FieldGrid>
        </FormSection>

        <FormSection label="Variables" description="Plain environment variables set in the sandbox. Not for secrets: an agent binds those itself.">
          <KeyValueRows
            rows={draft.variables}
            onChange={(variables) => patchDraft({ variables })}
            makeRow={() => ({ key: '', value: '' })}
            addLabel="Add variable"
            removeLabel="Remove variable"
            keyLabel="Name"
            valueLabel="Value"
            keyPlaceholder="pip_index_url"
            valuePlaceholder="https://pypi.example.com/simple"
            emptyTitle="No variables"
            emptyHint="The image's own environment is used as it is."
          />
          <FieldError>{problems.variables}</FieldError>
        </FormSection>

        <FormSection label="Tools" description="What the image already holds, so the agent knows it can use it. Nothing is installed from this list.">
          <KeyValueRows
            rows={draft.tools}
            onChange={(tools) => patchDraft({ tools })}
            makeRow={() => ({ key: '', value: '' })}
            addLabel="Add tool"
            removeLabel="Remove tool"
            keyLabel="Name"
            valueLabel="What it is for"
            keyPlaceholder="gh"
            valuePlaceholder="GitHub CLI, signed in through GITHUB_TOKEN"
            emptyTitle="No tools declared"
            emptyHint="The agent is told only what the platform itself provides."
          />
          <FieldError>{problems.tools}</FieldError>
        </FormSection>
      </div>
    </div>
  )
}
