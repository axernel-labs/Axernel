import type { ReactNode } from "react";
import { Outlet } from "react-router-dom";
import { AppSidebar } from "@/components/app-sidebar";
import { PEER_SHEET_SLOT_ID } from "@/components/ui/drawer";
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar";
import { useShellOpen } from "@/hooks/use-shell-open";

/** The frame: navigation on the paper, the page on a sheet beside it. */
export function AppLayout({
  children,
  defaultSidebarOpen,
}: {
  children?: ReactNode;
  /** Start expanded or on the 56px rail instead of reading the breakpoint.
   *  Stories pin it; the breakpoint and the user's toggle take over from
   *  there. */
  defaultSidebarOpen?: boolean;
}) {
  const [open, setOpen] = useShellOpen(defaultSidebarOpen);
  return (
    <SidebarProvider open={open} onOpenChange={setOpen}>
      <div className="flex h-screen max-h-screen w-full overflow-hidden bg-background py-2 pr-2">
        <AppSidebar />
        {/* `min-h-full` on the page is what lets a full-bleed screen fill the
            sheet while a long list scrolls it. */}
        <SidebarInset className="min-h-0 overflow-auto rounded-[14px] border border-border bg-card">
          {children ?? <Outlet />}
        </SidebarInset>
        {/* A detached `DrawerRegion` portals itself in here, and while it is
            empty the div is zero-wide with no gap. The slot has to be in the
            DOM before the region looks for it, so it is always rendered. */}
        <div id={PEER_SHEET_SLOT_ID} className="peer-sheet min-h-0 [&>*]:ml-2" />
      </div>
    </SidebarProvider>
  );
}
