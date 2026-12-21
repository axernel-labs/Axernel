import { useRef, useState } from 'react'
import { SkillBundleSourceType } from '@/api/contract'
import type { SkillBundle } from '@/api/skill-bundles'
import { FieldShell } from '@/components/branded'
import { DialogForm } from '@/components/shared/dialog-form'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { formatBytes } from '@/calc/format-bytes'
import { ARCHIVE_EXTENSIONS, initialSkillBundleDraft, skillBundleProblem, type SkillBundleDraft } from '@/calc/skill-bundle-draft'
import { SOURCE_LABEL } from './labels'

type TextField = 'name' | 'description' | 'inlineContent' | 'githubUrl' | 'githubRef' | 'githubPath'

/** A new bundle, or a new version of `bundle`. Each save is a new version. */
export function SkillBundleDialog({
  open,
  bundle,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  bundle?: SkillBundle
  onOpenChange: (open: boolean) => void
  onSubmit: (draft: SkillBundleDraft) => Promise<void>
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="form">
        <SkillBundleForm bundle={bundle} onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  )
}

function SkillBundleForm({
  bundle: opened,
  onSubmit,
  onCancel,
}: {
  bundle?: SkillBundle
  onSubmit: (draft: SkillBundleDraft) => Promise<void>
  onCancel: () => void
}) {
  const [bundle] = useState(opened)
  const [draft, setDraft] = useState(() => initialSkillBundleDraft(bundle))
  const picker = useRef<HTMLInputElement>(null)
  const text = (field: TextField) => ({
    id: `skill-bundle-${field}`,
    value: draft[field],
    onChange: (event: { target: { value: string } }) => setDraft({ ...draft, [field]: event.target.value }),
  })

  return (
    <DialogForm
      title={bundle ? `New version of ${bundle.name}` : 'New skill'}
      description={bundle ? `Saves version ${bundle.currentVersion.version + 1}. Existing agents keep their selected version.` : undefined}
      submitLabel={bundle ? 'Save new version' : 'Create skill'}
      problem={skillBundleProblem(draft, bundle ? 'version' : 'create')}
      onSubmit={() => onSubmit(draft)}
      onCancel={onCancel}
    >
      {!bundle && (
        <FieldShell label="Name" htmlFor="skill-bundle-name" required hint="Agents use this name with a specific version.">
          <Input placeholder="release-writing" {...text('name')} />
        </FieldShell>
      )}
      <FieldShell label="Description" htmlFor="skill-bundle-description" hint={bundle ? 'Saved with the new version. Clearing it removes it.' : undefined}>
        <Input placeholder="House style for release notes" {...text('description')} />
      </FieldShell>
      <FieldShell label="Source" htmlFor="skill-bundle-source" required>
        <Select value={draft.sourceType} onValueChange={(sourceType) => setDraft({ ...draft, sourceType: sourceType as SkillBundleSourceType })}>
          <SelectTrigger id="skill-bundle-source">
            <SelectValue placeholder="Choose one" />
          </SelectTrigger>
          <SelectContent>
            {Object.values(SkillBundleSourceType).map((type) => (
              <SelectItem key={type} value={type}>
                {SOURCE_LABEL[type]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </FieldShell>
      {draft.sourceType === SkillBundleSourceType.inline && (
        <FieldShell label="SKILL.md" htmlFor="skill-bundle-inlineContent" required hint="Paste the entire SKILL.md file, including its YAML header.">
          <Textarea rows={10} className="font-mono text-meta" placeholder={'---\nname: release-writing\ndescription: Writes release notes in house style\n---\n\n# Release notes'} {...text('inlineContent')} />
        </FieldShell>
      )}
      {draft.sourceType === SkillBundleSourceType.archive && (
        <FieldShell label="Archive" required hint="Place SKILL.md at the top level of the .zip or .tar.gz file.">
          <div className="flex min-w-0 items-center gap-3">
            <Button type="button" variant="outline" onClick={() => picker.current!.click()}>
              {draft.archive ? 'Choose another file' : 'Choose file'}
            </Button>
            {draft.archive && (
              <span className="truncate font-mono text-meta text-fg-2" title={draft.archive.name}>
                {`${draft.archive.name} · ${formatBytes(draft.archive.size)}`}
              </span>
            )}
          </div>
          <input
            ref={picker}
            type="file"
            hidden
            aria-label="Archive file"
            accept={ARCHIVE_EXTENSIONS.join(',')}
            onChange={(event) => {
              const [file] = event.target.files ?? []
              // Clearing lets the same file be chosen again after a refusal.
              event.target.value = ''
              if (file) setDraft({ ...draft, archive: file })
            }}
          />
        </FieldShell>
      )}
      {draft.sourceType === SkillBundleSourceType.github && (
        <>
          <FieldShell label="Repository URL" htmlFor="skill-bundle-githubUrl" required hint="A public repository">
            <Input className="font-mono" placeholder="https://github.com/anthropics/skills" {...text('githubUrl')} />
          </FieldShell>
          <FieldShell label="Branch or tag" htmlFor="skill-bundle-githubRef" required hint="Each new session fetches the selected branch or tag.">
            <Input className="font-mono" placeholder="main" {...text('githubRef')} />
          </FieldShell>
          <FieldShell label="Folder" htmlFor="skill-bundle-githubPath" hint="Within the repository; the root when blank">
            <Input className="font-mono" placeholder="skills/release-writing" {...text('githubPath')} />
          </FieldShell>
        </>
      )}
    </DialogForm>
  )
}
