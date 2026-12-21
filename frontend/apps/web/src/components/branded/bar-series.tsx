import { cn } from "@/lib/utils";

export type SeriesBar = {
  key: string;
  /** Names the bar: a day, a week. Read under the plot and in the table. */
  label: string;
  value: number;
  /** What the bar stands for in words: its tooltip and its table cell. */
  detail: string;
};

const AXIS_STEPS = 3;
const MAX_X_LABELS = 5;
const COMPACT = new Intl.NumberFormat("en-US", { notation: "compact", maximumSignificantDigits: 2 });

/** The smallest of 1, 2, 3, 5 times a power of ten that fits the peak in `AXIS_STEPS` steps. */
function axisStep(peak: number): number {
  const raw = (peak || AXIS_STEPS) / AXIS_STEPS;
  const magnitude = 10 ** Math.floor(Math.log10(raw));
  return magnitude * ([1, 2, 3, 5].find((nice) => nice * magnitude >= raw) ?? 10);
}

/**
 * A bar per step of a series, for a trend whose shape is the fact (§7). Ink
 * only: the bars report a quantity, not a state, so they take no state colour.
 *
 * The picture is hidden from assistive tech and the same series is offered as
 * a table, so nothing is readable by pointer alone. Nothing here moves, so
 * there is no motion to reduce.
 */
export function BarSeries({
  bars,
  caption,
  valueHeading,
  emptyLabel,
  className,
}: {
  bars: SeriesBar[];
  caption: string;
  /** The table's value column, for example "Runs". */
  valueHeading: string;
  /** Said across the plot when every bar is zero. */
  emptyLabel: string;
  className?: string;
}) {
  const peak = Math.max(...bars.map((bar) => bar.value));
  const step = axisStep(peak);
  const top = step * AXIS_STEPS;
  // Counted back from the last bar, so the newest step is always named.
  const labelEvery = Math.max(1, Math.ceil((bars.length - 1) / (MAX_X_LABELS - 1)));

  return (
    <figure data-slot="bar-series" className={cn("grid min-w-0 grid-cols-[auto_minmax(0,1fr)] gap-x-2", className)}>
      <div aria-hidden className="flex h-40 flex-col justify-between text-right text-column tabular-nums text-fg-muted">
        {Array.from({ length: AXIS_STEPS + 1 }, (_, index) => (
          <span key={index} className="-my-2">
            {COMPACT.format(top - index * step)}
          </span>
        ))}
      </div>
      <div
        aria-hidden
        className="relative flex h-40 items-end border-b border-border bg-[linear-gradient(var(--border-subtle)_1px,transparent_1px)] [background-size:100%_calc(100%/3)]"
      >
        {bars.map((bar) => (
          <div key={bar.key} title={`${bar.label} · ${bar.detail}`} className="group flex h-full min-w-0 flex-1 items-end">
            <div
              className={cn("mx-auto min-h-0.5 w-[calc(100%-12px)] min-w-0.5 rounded-t", bar.value === 0 ? "bg-border-strong" : "bg-fg-2 group-hover:bg-foreground")}
              style={{ height: `${(bar.value / top) * 100}%` }}
            />
          </div>
        ))}
        {peak === 0 && <span className="absolute inset-0 flex items-center justify-center text-meta text-fg-muted">{emptyLabel}</span>}
      </div>
      <div aria-hidden className="col-start-2 flex pt-2 text-column tabular-nums text-fg-muted">
        {bars.map((bar, index) => (
          <span key={bar.key} className="flex min-w-0 flex-1 justify-center whitespace-nowrap">
            {(bars.length - 1 - index) % labelEvery === 0 && bar.label}
          </span>
        ))}
      </div>
      <table className="sr-only">
        <caption>{caption}</caption>
        <thead>
          <tr>
            <th scope="col">Period</th>
            <th scope="col">{valueHeading}</th>
          </tr>
        </thead>
        <tbody>
          {bars.map((bar) => (
            <tr key={bar.key}>
              <th scope="row">{bar.label}</th>
              <td>{bar.detail}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </figure>
  );
}
