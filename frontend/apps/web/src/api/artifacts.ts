import { projectPath, seg } from './scope'

function artifactPath(artifactId: string): string {
  return `${projectPath()}/artifacts/${seg(artifactId)}`
}

/** Same-origin cookies authorise it, so a download is a plain link. Refused
 *  with 400 `artifact_not_ready` until the artifact is `Available`. */
export function artifactContentPath(artifactId: string): string {
  return `${artifactPath(artifactId)}/content`
}
