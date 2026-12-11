import * as React from "react"

import { cn } from "@/lib/utils"

const TEXTAREA_VARIANTS = {
  default:
    "[outline-width:1px] [outline-style:solid] [outline-color:var(--border)] placeholder:text-fg-muted aria-invalid:[outline-color:var(--danger)] bg-card shadow-sm flex field-sizing-content min-h-16 w-full rounded-md px-3 py-2 text-body font-normal transition-[color,box-shadow,border-color] hover:[outline-color:var(--border-strong)] disabled:hover:[outline-color:var(--border)] disabled:cursor-not-allowed disabled:opacity-50 focus-ring-edge",
  // The one grey well: no field outline of its own, monospace,
  // for JSON and instructions bodies. A caller that needs an invalid outline
  // wraps it, the same way `JsonEditor` outlines its whole card.
  well: "w-full resize-none bg-[var(--well)] px-3.5 py-3 font-mono text-meta leading-relaxed text-foreground outline-none disabled:opacity-50",
} as const

function Textarea({
  className,
  variant = "default",
  ...props
}: React.ComponentProps<"textarea"> & { variant?: keyof typeof TEXTAREA_VARIANTS }) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(TEXTAREA_VARIANTS[variant], className)}
      {...props}
    />
  )
}

export { Textarea }
