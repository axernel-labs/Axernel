import { createHash } from 'node:crypto'
import { createReadStream } from 'node:fs'
import { lstat, readdir } from 'node:fs/promises'
import path from 'node:path'

import { Skill } from '@strands-agents/sdk/vended-plugins/skills'

export type SkillIdentity = { readonly name: string; readonly sha256: string }
export type SelectedSkills = {
  readonly skills: readonly Skill[]
  readonly identities: readonly SkillIdentity[]
}

async function skillDigest(directory: string): Promise<string> {
  const files: string[] = []

  async function collect(relativeDirectory: string): Promise<void> {
    const entries = await readdir(path.join(directory, relativeDirectory), { withFileTypes: true })
    for (const entry of entries) {
      const relativePath = path.join(relativeDirectory, entry.name)
      if (entry.isSymbolicLink()) throw new Error(`Skill contains a symbolic link: ${relativePath}`)
      if (entry.isDirectory()) {
        await collect(relativePath)
      } else if (entry.isFile()) {
        files.push(relativePath)
      } else {
        throw new Error(`Skill contains an unsupported file: ${relativePath}`)
      }
    }
  }

  if (!(await lstat(directory)).isDirectory())
    throw new Error(`Skill directory is not a directory: ${directory}`)
  await collect('')
  const digest = createHash('sha256')
  for (const relativePath of files.sort()) {
    const filePath = path.join(directory, relativePath)
    const file = await lstat(filePath)
    if (!file.isFile()) throw new Error(`Skill file changed while loading: ${relativePath}`)
    const contentDigest = createHash('sha256')
    for await (const chunk of createReadStream(filePath) as AsyncIterable<Buffer>) contentDigest.update(chunk)
    digest.update(relativePath)
    digest.update('\0')
    digest.update(String(file.mode & 0o777))
    digest.update('\0')
    digest.update(contentDigest.digest('hex'))
    digest.update('\n')
  }
  return digest.digest('hex')
}

export async function loadSelectedSkills(directories: readonly string[]): Promise<SelectedSkills> {
  const entries = await Promise.all(
    directories.map(async (directory) => {
      const sha256 = await skillDigest(directory)
      const skill = Skill.fromFile(directory, { strict: true })
      return { skill, identity: { name: skill.name, sha256 } }
    }),
  )
  const identities = entries
    .map((entry) => entry.identity)
    .sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0))
  if (new Set(identities.map((identity) => identity.name)).size !== identities.length)
    throw new Error('Selected skill names must be unique')
  return { skills: entries.map((entry) => entry.skill), identities }
}
