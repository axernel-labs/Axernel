import { RunStatusPhase, SessionState } from "@/api/contract";

/**
 * The single word→variant brain. Every status string the backend can emit is
 * mapped here, categorized by resource domain, each case listing that
 * resource's complete closed vocabulary.
 *
 * Rules: unknown non-empty word → "info" (visibly unrecognized, never a
 * silent green); empty/missing → "neutral". Do NOT add regexes or share word
 * lists across domains: one case per resource is the point.
 */

export type StatusVariant = "ready" | "pending" | "error" | "info" | "neutral";

export type StatusDomain = "session" | "run" | "modelProvider" | "modelProviderCredentials" | "mcpAuthorization";

// Idle is ready for the next run; requires_action waits on someone (warn
// tier); closed is inert. A session never fails, only its runs do.
const SESSION: Record<SessionState, StatusVariant> = {
  [SessionState.SESSION_STATE_IDLE]: "ready",
  [SessionState.SESSION_STATE_RUNNING]: "info",
  [SessionState.SESSION_STATE_REQUIRES_ACTION]: "pending",
  [SessionState.SESSION_STATE_CLOSED]: "neutral",
};

// Pending has not started; the in-flight phases read info; Cancelled is
// someone's choice, not a fault, so inert.
const RUN: Record<RunStatusPhase, StatusVariant> = {
  [RunStatusPhase.Pending]: "neutral",
  [RunStatusPhase.Preparing]: "info",
  [RunStatusPhase.Running]: "info",
  [RunStatusPhase.Publishing]: "info",
  [RunStatusPhase.Completed]: "ready",
  [RunStatusPhase.Failed]: "error",
  [RunStatusPhase.Cancelled]: "neutral",
};

// Condition reasons have no generated enum: the spec types them as strings.
// A model provider's GatewaySynced reason (`internal/models/model_provider.go`).
const MODEL_PROVIDER: Record<string, StatusVariant> = {
  Synced: "ready",
  SyncPending: "pending",
  SyncFailed: "error",
  SyncRejected: "error",
};

// A model provider's CredentialsVerified reason (`internal/models/model_provider.go`), and the console's own pending word.
const MODEL_PROVIDER_CREDENTIALS: Record<string, StatusVariant> = {
  CredentialsAccepted: "ready",
  CredentialsRejected: "error",
  CredentialsCheckRetrying: "pending",
  CredentialsUnchecked: "neutral",
  CredentialsPending: "pending",
};

// An MCP authorization's Ready reason (`internal/models/mcp_authorization.go`).
const MCP_AUTHORIZATION: Record<string, StatusVariant> = {
  Deleting: "pending",
  DiscoverySucceeded: "ready",
  VerificationPending: "pending",
  AwaitingConsent: "pending",
  ConsentExpired: "error",
  ConsentFailed: "error",
  DiscoveryFailed: "error",
};

const DOMAINS: Record<StatusDomain, Record<string, StatusVariant>> = {
  session: SESSION,
  run: RUN,
  modelProvider: MODEL_PROVIDER,
  modelProviderCredentials: MODEL_PROVIDER_CREDENTIALS,
  mcpAuthorization: MCP_AUTHORIZATION,
};

export function statusVariant(domain: StatusDomain, state?: string | null): StatusVariant {
  const word = (state ?? "").trim();
  if (!word) return "neutral";
  return Object.prototype.hasOwnProperty.call(DOMAINS[domain], word) ? DOMAINS[domain][word] : "info";
}

/**
 * The word the backend sent, made readable: `InProgress` becomes `In progress`,
 * `image_pull_failed` becomes `Image pull failed`.
 *
 * The raw state is shown rather than a bucket label because the buckets are
 * lossy: two words can share a variant and which one you are looking at
 * changes what you do next.
 */
export function humanise(state: string): string {
  const words = state
    .trim()
    .replace(/[_-]+/g, " ")
    .replace(/([a-z0-9])([A-Z])/g, "$1 $2")
    .toLowerCase()
    .split(/\s+/)
    .filter(Boolean);
  if (!words.length) return "";
  return (
    words[0].charAt(0).toUpperCase() +
    words[0].slice(1) +
    (words.length > 1 ? " " + words.slice(1).join(" ") : "")
  );
}

export const NEEDS_REPLY = "Needs a reply";

/** A state's own word made readable, or a plainer one where the app has it. */
export function statusWord(domain: StatusDomain, state?: string | null): string {
  if (domain === "session" && state === SessionState.SESSION_STATE_REQUIRES_ACTION) return NEEDS_REPLY;
  if (domain === "mcpAuthorization") {
    switch (state) {
      case "DiscoverySucceeded": return "Verified";
      case "DiscoveryFailed": return "Verification failed";
      case "VerificationPending": return "Awaiting verification";
    }
  }
  return humanise(state ?? "") || "Unknown";
}
