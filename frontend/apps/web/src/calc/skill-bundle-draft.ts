import { SkillBundleSourceType } from '@/api/contract'
import type { SkillBundle, SkillBundleSourceInput } from '@/api/skill-bundles'
import { missingSentence } from './list-in-words'

export type SkillBundleDraft = {
  name: string
  description: string
  sourceType: SkillBundleSourceType | ''
  inlineContent: string
  /** The archive picked from disk, uploaded as an organisation file on submit. */
  archive: File | null
  githubUrl: string
  githubRef: string
  githubPath: string
}

// The archive formats the platform unpacks.
export const ARCHIVE_EXTENSIONS = ['.zip', '.tar.gz', '.tgz']
export const ARCHIVE_NOT_SUPPORTED = 'The archive must be a .zip or .tar.gz file'
export const GITHUB_URL_NOT_GITHUB = 'The repository must be a public https://github.com URL'

/** Blank for a new skill; a new version starts from the current one. An
 *  archive is always picked again. */
export function initialSkillBundleDraft(bundle?: SkillBundle): SkillBundleDraft {
  const source = bundle?.currentVersion.source
  return {
    name: bundle?.name ?? '', description: bundle?.description ?? '', sourceType: source?.type ?? '', inlineContent: source?.inline?.content ?? '', archive: null,
    githubUrl: source?.github?.url ?? '', githubRef: source?.github?.ref ?? '', githubPath: source?.github?.path ?? '',
  }
}

function missingSource(draft: SkillBundleDraft): string[] {
  switch (draft.sourceType) {
    case SkillBundleSourceType.inline:
      return draft.inlineContent.trim() ? [] : ['the SKILL.md text']
    case SkillBundleSourceType.archive:
      return []
    case SkillBundleSourceType.github:
      return [...(draft.githubUrl.trim() ? [] : ['a repository URL']), ...(draft.githubRef.trim() ? [] : ['a branch or tag'])]
    case '':
      return []
  }
}

function isGitHubUrl(text: string): boolean {
  try {
    const url = new URL(text.trim())
    return url.protocol === 'https:' && url.hostname === 'github.com' && url.pathname.split('/').filter(Boolean).length >= 2
  } catch {
    return false
  }
}

/** A new bundle needs a name; a new version only a source. */
export function skillBundleProblem(draft: SkillBundleDraft, mode: 'create' | 'version'): string | null {
  const missing = missingSentence('Enter', [...(mode === 'create' && !draft.name.trim() ? ['a name'] : []), ...missingSource(draft)])
  const unpicked = !draft.sourceType
    ? 'Pick where the skills come from'
    : draft.sourceType === SkillBundleSourceType.archive && !draft.archive
      ? 'Choose an archive file'
      : null
  if (missing || unpicked) return [missing, unpicked].filter(Boolean).join('. ')
  if (draft.archive && draft.sourceType === SkillBundleSourceType.archive && !ARCHIVE_EXTENSIONS.some((extension) => draft.archive!.name.toLowerCase().endsWith(extension))) {
    return ARCHIVE_NOT_SUPPORTED
  }
  if (draft.sourceType === SkillBundleSourceType.github && !isGitHubUrl(draft.githubUrl)) return GITHUB_URL_NOT_GITHUB
  return null
}

/** The source the API takes. An archive names the organisation file it was
 *  uploaded as, so the caller uploads first and passes the file's id. */
export function toSourceInput(draft: SkillBundleDraft, archiveFileId?: string): SkillBundleSourceInput {
  switch (draft.sourceType as SkillBundleSourceType) {
    case SkillBundleSourceType.inline:
      return { type: SkillBundleSourceType.inline, inline: { content: draft.inlineContent } }
    case SkillBundleSourceType.archive:
      return { type: SkillBundleSourceType.archive, archive: { fileId: archiveFileId! } }
    case SkillBundleSourceType.github:
      return {
        type: SkillBundleSourceType.github,
        github: { url: draft.githubUrl.trim(), ref: draft.githubRef.trim(), ...(draft.githubPath.trim() ? { path: draft.githubPath.trim() } : {}) },
      }
  }
}

