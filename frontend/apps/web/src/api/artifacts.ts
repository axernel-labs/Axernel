import type { components } from './contract'
import { platformFetch } from './client'
import { projectPath, seg } from './scope'

export type Artifact = components['schemas']['Artifact']

function artifactPath(artifactId: string): string {
  return `${projectPath()}/artifacts/${seg(artifactId)}`
}

/** A run lists its artifacts by id in `status.artifacts`; this reads one. */
export async function getArtifact(artifactId: string): Promise<Artifact> {
  return platformFetch<Artifact>(artifactPath(artifactId))
}

/** Same-origin cookies authorise it, so a download is a plain link. Refused
 *  with 400 `artifact_not_ready` until the artifact is `Available`. */
export function artifactContentPath(artifactId: string): string {
  return `${artifactPath(artifactId)}/content`
}
