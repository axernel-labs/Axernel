import { describe, expect, it } from 'vitest'
import { SkillBundleSourceType } from '@/api/contract'
import { ARCHIVE_NOT_SUPPORTED, emptySkillBundleDraft, GITHUB_URL_NOT_GITHUB, skillBundleProblem, toSourceInput, type SkillBundleDraft } from './skill-bundle-draft'

const draft = (patch: Partial<SkillBundleDraft>): SkillBundleDraft => ({ ...emptySkillBundleDraft(), name: 'release-writing', ...patch })

const archive = (name: string) => new File(['zip'], name)

describe('skillBundleProblem', () => {
  it('asks a new bundle for its name and its source at once', () => {
    expect(skillBundleProblem(emptySkillBundleDraft(), 'create')).toBe('Enter a name. Pick where the skills come from')
  })

  it('needs no name for a new version', () => {
    expect(skillBundleProblem(draft({ name: '', sourceType: SkillBundleSourceType.inline, inlineContent: '# Skill' }), 'version')).toBeNull()
  })

  it('names what a GitHub source still needs', () => {
    expect(skillBundleProblem(draft({ sourceType: SkillBundleSourceType.github }), 'create')).toBe('Enter a repository URL and a branch or tag')
  })

  it('asks for an archive file before anything is uploaded', () => {
    expect(skillBundleProblem(draft({ sourceType: SkillBundleSourceType.archive }), 'create')).toBe('Choose an archive file')
  })

  it.each([['skills.zip', null], ['skills.tar.gz', null], ['skills.TGZ', null], ['SKILL.md', ARCHIVE_NOT_SUPPORTED]])('reads an archive named %s as %s', (name, problem) => {
    expect(skillBundleProblem(draft({ sourceType: SkillBundleSourceType.archive, archive: archive(name) }), 'create')).toBe(problem)
  })

  it.each(['https://gitlab.com/a/b', 'github.com/a/b', 'https://github.com/only-owner'])('refuses %s as a GitHub repository', (githubUrl) => {
    expect(skillBundleProblem(draft({ sourceType: SkillBundleSourceType.github, githubUrl, githubRef: 'main' }), 'create')).toBe(GITHUB_URL_NOT_GITHUB)
  })
})

describe('toSourceInput', () => {
  it('names the uploaded archive by its file id', () => {
    expect(toSourceInput(draft({ sourceType: SkillBundleSourceType.archive, archive: archive('s.zip') }), 'file-1')).toEqual({
      type: SkillBundleSourceType.archive,
      archive: { fileId: 'file-1' },
    })
  })

  it('leaves out a blank GitHub path', () => {
    expect(toSourceInput(draft({ sourceType: SkillBundleSourceType.github, githubUrl: ' https://github.com/axernel/skills ', githubRef: 'main' }))).toEqual({
      type: SkillBundleSourceType.github,
      github: { url: 'https://github.com/axernel/skills', ref: 'main' },
    })
  })
})
