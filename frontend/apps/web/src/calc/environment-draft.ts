import { EnvironmentOwner } from '@/api/contract'
import type { CreateEnvironmentRequest, Environment, EnvironmentSpec, UpdateEnvironmentRequest } from '@/api/environments'
import { firstDuplicate, VARIABLE_NAME, wholeNumberProblem } from './form-rules'

export const ENVIRONMENT_OWNER_LABEL: Record<EnvironmentOwner, string> = {
  [EnvironmentOwner.ENVIRONMENT_OWNER_PLATFORM]: 'Platform',
  [EnvironmentOwner.ENVIRONMENT_OWNER_PROJECT]: 'Project',
}

export type VariableRow = { key: string; value: string }
export type ToolRow = { key: string; value: string }

/** The environment editor's state, as the form shows it. Variables and tools
 *  are rows (`key` the name, `value` the value or description), the shape
 *  `KeyValueRows` edits. */
export type EnvironmentDraft = {
  name: string
  description: string
  image: string
  cpu: number
  memoryMiB: number
  variables: VariableRow[]
  tools: ToolRow[]
}

export type EnvironmentDraftProblems = Partial<Record<'name' | 'image' | 'cpu' | 'memoryMiB' | 'variables' | 'tools', string>>

export function blankEnvironmentDraft(): EnvironmentDraft {
  return { name: '', description: '', image: '', cpu: 1, memoryMiB: 2048, variables: [], tools: [] }
}

export function draftFromEnvironment(environment: Environment): EnvironmentDraft {
  const { image, resources, variables = {}, tools = [] } = environment.currentVersion.spec
  return {
    name: environment.name,
    description: environment.description,
    image,
    cpu: resources.cpu,
    memoryMiB: resources.memoryMiB,
    variables: Object.entries(variables).map(([key, value]) => ({ key, value })),
    tools: tools.map(({ name, description }) => ({ key: name, value: description })),
  }
}

export function variablesProblem(rows: VariableRow[]): string | undefined {
  const invalid = rows.find((row) => !VARIABLE_NAME.test(row.key.trim()))
  if (invalid) return 'Each variable name is letters, digits and underscores, and does not start with a digit.'
  const repeated = firstDuplicate(rows.map((row) => row.key.trim()))
  return repeated && `Variable ${repeated} is set more than once.`
}

export function toolsProblem(rows: ToolRow[]): string | undefined {
  if (rows.some((row) => !row.key.trim() || !row.value.trim())) return 'Every tool needs a name and a description.'
  const repeated = firstDuplicate(rows.map((row) => row.key.trim()))
  return repeated && `Tool ${repeated} is listed more than once.`
}

export function environmentDraftProblems(draft: EnvironmentDraft): EnvironmentDraftProblems {
  const problems: EnvironmentDraftProblems = {
    name: draft.name.trim() ? undefined : 'Enter a name.',
    image: draft.image.trim() ? undefined : 'Enter an image.',
    cpu: wholeNumberProblem(draft.cpu),
    memoryMiB: wholeNumberProblem(draft.memoryMiB),
    variables: variablesProblem(draft.variables),
    tools: toolsProblem(draft.tools),
  }
  return Object.fromEntries(Object.entries(problems).filter(([, problem]) => problem)) as EnvironmentDraftProblems
}

export function hasEnvironmentDraftProblems(problems: EnvironmentDraftProblems): boolean {
  return Object.keys(problems).length > 0
}

function specFromDraft(draft: EnvironmentDraft): EnvironmentSpec {
  return {
    image: draft.image.trim(),
    resources: { cpu: draft.cpu, memoryMiB: draft.memoryMiB },
    variables: Object.fromEntries(draft.variables.map((row) => [row.key.trim(), row.value])),
    tools: draft.tools.map((row) => ({ name: row.key.trim(), description: row.value.trim() })),
  }
}

export function createEnvironmentRequestFromDraft(draft: EnvironmentDraft): CreateEnvironmentRequest {
  return { name: draft.name.trim(), description: draft.description.trim(), spec: specFromDraft(draft) }
}

export function updateEnvironmentRequestFromDraft(draft: EnvironmentDraft, baseVersion: number): UpdateEnvironmentRequest {
  return { name: draft.name.trim(), description: draft.description.trim(), baseVersion, spec: specFromDraft(draft) }
}

/** `2 GiB`: memory in GiB once it is a whole number of them. */
export function memoryLabel(memoryMiB: number): string {
  return memoryMiB % 1024 === 0 ? `${memoryMiB / 1024} GiB` : `${memoryMiB} MiB`
}

/** `2 CPU, 2 GiB`. */
export function resourcesLabel({ cpu, memoryMiB }: EnvironmentSpec['resources']): string {
  return `${cpu} CPU, ${memoryLabel(memoryMiB)}`
}
