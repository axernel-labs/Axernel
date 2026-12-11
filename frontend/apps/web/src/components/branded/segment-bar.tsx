import { cn } from "@/lib/utils";

export type SegmentTone = "success" | "info" | "warn" | "danger" | "neutral";

export type Segment = { key: string; label: string; value: number; tone: SegmentTone };

const FILL: Record<SegmentTone, string> = {
  success: "bg-success",
  info: "bg-info",
  warn: "bg-warn",
  danger: "bg-danger",
  neutral: "bg-fg-muted",
};

/**
 * One whole split into its parts, for a distribution (§7). The legend is the
 * text alternative: every part is named and counted in words, so the bar is
 * hidden from assistive tech and the swatch is a key, not a second status.
 * With nothing to split, the track stays an empty well.
 */
export function SegmentBar({ segments, className }: { segments: Segment[]; className?: string }) {
  const present = segments.filter((segment) => segment.value > 0);
  return (
    <div data-slot="segment-bar" className={cn("flex min-w-0 flex-col gap-3", className)}>
      <div aria-hidden className="flex h-2 gap-0.5 overflow-hidden rounded-full bg-[var(--well)]">
        {present.map((segment) => (
          <div key={segment.key} className={cn("min-w-0.5 basis-0", FILL[segment.tone])} style={{ flexGrow: segment.value }} />
        ))}
      </div>
      <ul className="flex flex-wrap gap-x-5 gap-y-1">
        {segments.map((segment) => (
          <li key={segment.key} className="flex items-center gap-1.5 text-meta text-fg-2">
            <span aria-hidden className={cn("size-2 rounded-[2px]", FILL[segment.tone])} />
            {segment.label}
            <span className="tabular-nums text-foreground">{segment.value.toLocaleString("en-US")}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
