import { useState, type ComponentProps } from "react"
import { Search } from "lucide-react"
import { Link } from "react-router-dom"
import { AxernelMark } from "@/components/branded"
import { CommandPalette } from "@/components/command-palette"
import { apiTokensItem, navGroups } from "@/components/nav-items"
import { NavItem } from "@/components/nav-item"
import { NavUser } from "@/components/nav-user"
import { ScopeSwitcher } from "@/components/scope-switcher"
import { ThemeToggle } from "@/components/theme-toggle"
import { Kbd } from "@/components/ui/kbd"
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "@/components/ui/sidebar"
import { useCurrentAccount } from "@/contexts/current-account-context"
import { useCurrentProject } from "@/contexts/current-project-context"
import { useNavCounts } from "@/hooks/use-nav-counts"
import { ROUTES } from "@/lib/routes"

/** The frame's navigation: what the screens are scoped to, search, then every
 *  destination from `navGroups`. What belongs to the person sits at the foot. */
export function AppSidebar(props: ComponentProps<typeof Sidebar>) {
  const { account, signOut } = useCurrentAccount();
  const { status, project } = useCurrentProject();
  const counts = useNavCounts(status === "ready" ? (project?.id ?? null) : null);
  const [searching, setSearching] = useState(false);

  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader className="gap-1 px-3 pb-0 pt-4">
        {/* Named for the product, not its destination, so a screen reader does
            not announce this link and the Home row identically. */}
        <Link to={ROUTES.home} aria-label="Axernel" className="focus-ring-edge mb-2 ml-1 flex h-8 items-center rounded-md">
          <span className="rail-logo block overflow-hidden">
            <AxernelMark className="max-w-none" />
          </span>
        </Link>
        <ScopeSwitcher />
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton tooltip="Search" onClick={() => setSearching(true)} className="font-normal text-fg-muted">
              <Search />
              <span className="rail-x flex-1">
                <span className="flex items-center justify-between">
                  Search
                  <Kbd keys="mod+k" />
                </span>
              </span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent className="gap-0.5 px-3">
        {navGroups.map((group) => (
          <SidebarGroup key={group.label} className="gap-0.5 p-0 pt-2">
            {/* The label and the hairline share one 24px block and cross-fade:
                collapsed there is no room for the word, and the grouping still
                has to show. The hairline is decorative, so it is hidden. */}
            <div className="relative">
              <SidebarGroupLabel className="rail-y h-auto overflow-hidden px-2.5 py-1 text-label font-medium leading-4 text-fg-muted">
                {group.label}
              </SidebarGroupLabel>
              <div aria-hidden className="rail-y-in absolute inset-0 m-auto h-px w-4 bg-border" />
            </div>
            <SidebarGroupContent>
              <SidebarMenu className="gap-0.5">
                {group.items.map((item) => (
                  <NavItem key={item.path} item={item} count={item.count && counts[item.count]} />
                ))}
              </SidebarMenu>
            </SidebarGroupContent>
          </SidebarGroup>
        ))}
      </SidebarContent>

      <SidebarFooter className="gap-0.5 px-3 pb-3 pt-2">
        <SidebarMenu>
          <NavItem item={apiTokensItem} />
        </SidebarMenu>
        <ThemeToggle presentation="row" />
        {/* 28px avatar against 16px glyphs: pulled out so their left edges agree. */}
        <div className="-mx-1 mt-1">
          <NavUser user={{ name: account?.name ?? "", email: account?.email ?? "", avatar: "" }} onSignOut={signOut} />
        </div>
      </SidebarFooter>
      <CommandPalette open={searching} onOpenChange={setSearching} />
    </Sidebar>
  )
}
