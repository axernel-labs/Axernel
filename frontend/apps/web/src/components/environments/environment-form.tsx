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
          <span className="text-meta text-fg-muted">{`A change to the image, resources, variables or tools saves version ${baseVersion + 1}. Existing agents keep their selected version.`}</span>
        )}
      </SaveBar>

      <div ref={failureSlot} className="mx-5 flex scroll-mt-40 flex-col gap-4 empty:hidden">
        {conflict && (
          <AlertBanner tone="danger" action={{ label: 'Keep my draft', onClick: () => void handleReload(), disabled: reloading }}>
            Someone saved a newer version. Saving your draft can overwrite their changes. Discard your draft to start from the latest version.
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
            <FieldShell label="Image" htmlFor="environment-image" required error={touched.image ? problems.image : undefined} hint="Use a digest (image@sha256:…) to run a specific build. To update the image, enter the new digest.">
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

        <FormSection label="Variables" description="These values are visible in the environment settings. Store passwords and API keys in Secrets instead.">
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
            emptyHint="Uses the image’s environment variables."
          />
          <FieldError>{problems.variables}</FieldError>
        </FormSection>

        <FormSection label="Tools" description="List tools already installed in the image. Adding a tool here only tells the agent about it.">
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
          />
          <FieldError>{problems.tools}</FieldError>
        </FormSection>
      </div>
    </div>
  )
}
