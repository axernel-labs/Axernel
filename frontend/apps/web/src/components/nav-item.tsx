import { Link, useLocation } from "react-router-dom";

import { SidebarMenuButton, SidebarMenuItem } from "@/components/ui/sidebar";
import { isNavItemActive, type NavItem as NavItemData } from "@/components/nav-items";

/** One sidebar destination, so active state, the collapsed tooltip and the
 *  count have one implementation instead of one per destination. */
export function NavItem({ item, count }: { item: NavItemData; count?: number }) {
  const { pathname } = useLocation();
  const Icon = item.icon;
  const active = isNavItemActive(pathname, item);

  return (
    <SidebarMenuItem>
      <SidebarMenuButton asChild tooltip={item.label} isActive={active}>
        <Link to={item.path} aria-current={active ? "page" : undefined}>
          <Icon />
          {/* `rail-x` closes a grid track from `1fr` to `0fr`, so the label
              travels at the rail's own speed instead of being guillotined by
              the button's overflow. The track clips exactly ONE child, hence
              the inner span. */}
          <span className="rail-x flex-1">
            <span className="flex items-center justify-between gap-2">
              <span className="truncate">{item.label}</span>
              {count !== undefined && <span className="font-mono text-label font-normal tabular-nums text-fg-muted">{count}</span>}
            </span>
          </span>
        </Link>
      </SidebarMenuButton>
    </SidebarMenuItem>
  );
}
