import { cn } from "@/lib/utils";

/**
 * The list-page row, shared so every list page is
 * literally the same code rather than the same intention (§11).
 *
 * It is **not** the `Table` primitive. `Table` is right for dense tabular
 * data, such as `backups-list.tsx` or the users list, where rows are ~40px, a
 * rule between them earns its place, and `text-body` is the size. A list PAGE
 * is a different object: 64px rows, no rule, a 14px name over a 12px second
 * line, and a 20px column gap. Every one of those is a `Table` default
 * overridden at the call site, and five pages overriding the same seven
 * defaults is a fork wearing a primitive's name.
 *
 * The measurements below are the list pages', taken off the running app:
 *
 * | | |
 * |---|---|
 * | Row | at least 64px, `px-3`, no rule, hover wash, inset focus ring. `-mx-3`, so the text lines up with the page and the wash runs past it |
 * | Column gap | **20px** |
 * | Header | `text-column` 13/20 **`fg-muted`**, one 1px rule, **0 gap to the first row** |
 * | Name | `text-name` 14/20 weight 500, `foreground` |
 * | Second line | `text-meta` 13/20 `fg-muted` |
 * | Every other cell | `text-meta` 13/20 `fg-muted`: the name is what a person scans for |
 */

/**
 * Shared by the header, every row and the skeleton, so the three can never
 * disagree about where a column starts. Callers supply a CSS track list
 * (`minmax(200px,320px) 180px 1fr`), which lands as `grid-template-columns`
 * rather than as a class: Tailwind generates arbitrary values by reading the
 * source, so a track list handed over at runtime can never become a class.
 */
export function listGrid(columns: string): { className: string; style: React.CSSProperties } {
  return { className: "grid items-center gap-5", style: { gridTemplateColumns: columns } };
}

export function DataListHeader({
  columns,
  labels,
}: {
  columns: string;
  /** One per track. An empty string draws the track and no label, which is
   *  how an actions or chevron column is titled, never with the word "Actions". */
  labels: string[];
}) {
  return (
    <div
      data-slot="data-list-header"
      className={cn(
        listGrid(columns).className,
        "-mx-3 border-b border-border-subtle px-3 pb-2 text-column text-fg-muted",
      )}
      style={listGrid(columns).style}
    >
      {labels.map((l, i) => (
        <div key={l || `col-${i}`}>{l}</div>
      ))}
    </div>
  );
}

export function DataListRow({
  columns,
  onActivate,
  label,
  expanded,
  className,
  children,
  ...rest
}: {
  columns: string;
  /** Makes the whole row the hit area, with a keyboard equivalent. Omit for a
   *  row that is not itself a destination. */
  onActivate?: () => void;
  /** Required when `onActivate` is set: what the row announces. */
  label?: string;
  /** Set on a row that opens in place rather than leading somewhere. */
  expanded?: boolean;
  className?: string;
  children: React.ReactNode;
} & Omit<React.ComponentProps<"div">, "onClick" | "onKeyDown" | "children">) {
  return (
    <div
      {...rest}
      data-slot="data-list-row"
      {...(onActivate
        ? {
          role: expanded === undefined ? "link" : "button",
          "aria-expanded": expanded,
          tabIndex: 0,
          "aria-label": label,
          onClick: onActivate,
          onKeyDown: (e: React.KeyboardEvent) => {
            if (e.key !== "Enter" && (e.key !== " " || expanded === undefined)) return;
            e.preventDefault();
            onActivate();
          },
        }
        : {})}
      style={{ ...listGrid(columns).style, ...rest.style }}
      className={cn(
        listGrid(columns).className,
        "group/row -mx-3 min-h-16 rounded-[10px] px-3 py-3 transition-colors",
        onActivate && "cursor-pointer",
        "hover:bg-[var(--wash-hover)] focus-ring-inset",
        className,
      )}
    >
      {children}
    </div>
  );
}

/**
 * The name, and, only when there is one, the machine string under it.
 *
 * **`mono` covers the WHOLE secondary line, so a mixed line cannot use it.**
 * §6: mono means a machine produced this and a machine will read it back.
 * Five of the seven callers pass a pure machine value (a host, a cluster id,
 * a branch), so `true` stays the default. But a line like
 * `default · main@a3f9d2e` is a project NAME and a ref, and setting the whole
 * thing in mono makes the project look like something you could paste into a
 * terminal.
 *
 * For that case pass a node and run `mono` off; `secondaryTitle` carries the
 * plain string for the tooltip, which a node cannot.
 */
export function DataListName({
  name,
  secondary,
  secondaryTitle,
  mono = true,
}: {
  name: string;
  secondary?: React.ReactNode;
  secondaryTitle?: string;
  mono?: boolean;
}) {
  const title = secondaryTitle ?? (typeof secondary === "string" ? secondary : undefined);
  return (
    <div data-slot="data-list-name" className="flex min-w-0 flex-col">
      <span className="truncate text-name font-medium text-foreground" title={name}>
        {name}
      </span>
      {secondary && (
        <span
          className={cn("truncate text-meta text-fg-muted", mono && "font-mono")}
          title={title}
        >
          {secondary}
        </span>
      )}
    </div>
  );
}

/**
 * Any other cell: 13/20, muted, truncating. `mono` for machine values.
 */
export function DataListCell({
  children,
  mono,
  numeric,
  title,
  className,
}: {
  children: React.ReactNode;
  mono?: boolean;
  numeric?: boolean;
  title?: string;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "truncate text-meta text-fg-muted",
        mono && "font-mono",
        numeric && "tabular-nums",
        className,
      )}
      title={title}
    >
      {children}
    </div>
  );
}

/**
 * The row's actions, revealed on approach: a control on every row at rest is
 * chrome competing with content.
 *
 * Hidden by opacity rather than by mounting, so each control keeps its tab stop
 * and the row does not reflow when the pointer arrives.
 */
export function DataListActions({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return (
    // A row's own actions are not a press of the row: without this, Edit on
    // an activatable row would also open what the row opens.
    <div
      data-slot="data-list-actions"
      onClick={(event) => event.stopPropagation()}
      onKeyDown={(event) => event.stopPropagation()}
      className={cn(
        "flex items-center justify-end gap-1 opacity-0 transition-opacity",
        "group-hover/row:opacity-100 group-focus-within/row:opacity-100",
        "has-[[data-state=open]]:opacity-100",
        className,
      )}
    >
      {children}
    </div>
  );
}

/** One column's placeholder: a single bar, or a stacked pair for a name cell. */
export type SkeletonBar = { w: number; h: 3 | 4 } | [{ w: number; h: 3 | 4 }, { w: number; h: 3 | 4 }] | null;

/**
 * Rows at the **real 64px pitch**, so nothing moves when the data lands (§11).
 *
 * A `wash-hover` block and **no shimmer**: §14 rules out ambient movement on a
 * working surface, which is why this does not use the `Skeleton` primitive,
 * whose `animate-pulse` is exactly that movement.
 *
 * Every row is the same width. Varying the widths
 * row to row was tried and dropped: it is a second thing to keep in step across
 * five pages, and the two-line name cell already stops the block reading as a
 * bar chart.
 */
export function DataListSkeleton({
  columns,
  shape,
  rows = 6,
}: {
  columns: string;
  /** One entry per track, in order. `null` draws an empty track. */
  shape: SkeletonBar[];
  rows?: number;
}) {
  const bar = (b: { w: number; h: 3 | 4 }, k: number) => (
    <div
      key={k}
      className={cn("rounded-sm bg-[var(--wash-hover)]", b.h === 4 ? "h-4" : "h-3")}
      style={{ width: b.w }}
    />
  );

  return (
    <div aria-hidden data-slot="data-list-skeleton">
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className={cn(listGrid(columns).className, "-mx-3 h-16 px-3")} style={listGrid(columns).style}>
          {shape.map((s, j) => {
            if (!s) return <div key={j} />;
            if (Array.isArray(s)) {
              return (
                <div key={j} className="flex min-w-0 flex-col gap-1.5">
                  {s.map((b, k) => bar(b, k))}
                </div>
              );
            }
            return <div key={j}>{bar(s, 0)}</div>;
          })}
        </div>
      ))}
    </div>
  );
}
