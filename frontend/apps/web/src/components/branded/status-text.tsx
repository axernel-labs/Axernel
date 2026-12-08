import { cn } from "@/lib/utils";
import { statusVariant, humanise, type StatusDomain, type StatusVariant } from "./status-variant";

/**
 * Status, said once, as a word (§4, §7).
 *
 * **The colour is derived, never passed.** This component takes no `children`,
 * no `variant`, no `className` and no `style`; the only inputs are the domain
 * and the state string the backend actually sent, and both the word and the
 * colour fall out of them. That is the whole point of it.
 *
 * A `variant` prop beside `children` would let a caller write a red row that
 * reads "Healthy". A prop pair cannot be made safe by convention; it has to
 * stop being a pair. Callers that need a coloured word use this.
 *
 * No dot. §7: a coloured dot at the left of a row AND the status word in a
 * column is saying it twice. The dot survives only where there is no room for
 * a word, which is not here.
 *
 * **The word alone, on the page's own ground.** Where the status needs a
 * container of its own (a header, where it sits beside a title rather than in
 * a column of its peers), the filled form is `StatusChip`.
 */
const TONE: Record<StatusVariant, string> = {
  ready: "text-success",
  pending: "text-warn",
  error: "text-danger",
  info: "text-info",
  neutral: "text-fg-muted",
};

export function StatusText({
  domain,
  state,
  /** Layout only: `text-meta` is the §3 size for row data. */
  size = "meta",
}: {
  domain: StatusDomain;
  state?: string | null;
  size?: "meta" | "body";
}) {
  const variant = statusVariant(domain, state);
  const word = humanise(state ?? "") || "Unknown";

  return (
    <span
      data-slot="status-text"
      data-status-variant={variant}
      className={cn(
        "font-medium whitespace-nowrap",
        size === "meta" ? "text-meta" : "text-body",
        TONE[variant],
      )}
    >
      {word}
    </span>
  );
}
