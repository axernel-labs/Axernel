import { cn } from "@/lib/utils";

/** A failure's stage as a person reads it. The caller maps its own domain
 *  (a run phase, a failure code) to a label and a tone, so the badge knows
 *  nothing about any API. */
export type StageTone = "info" | "warn" | "danger";
export type FailureStage = { label: string; tone: StageTone };

const TONE_CLASSES: Record<StageTone, string> = {
  info: "text-info bg-info-bg border-info-border",
  warn: "text-warn bg-warn-bg border-warn-border",
  danger: "text-danger bg-danger-bg border-danger-border",
};

export function StageBadge({
  stage,
  className,
}: {
  stage: FailureStage;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded border px-2 py-px text-label font-semibold",
        TONE_CLASSES[stage.tone],
        className,
      )}
    >
      {stage.label}
    </span>
  );
}
