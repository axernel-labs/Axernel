import { BarChart3, Bot, BrainCircuit, Box, FolderKanban, Gauge, KeyRound, ListChecks, Package, Paperclip, Plug, Server, UserRound, Users, type LucideIcon } from "lucide-react";
import { ROUTES, type RoutePath } from "@/lib/routes";

export interface NavItem {
  label: string;
  path: RoutePath;
  icon: LucideIcon;
  /** Sub-paths that must NOT mark the item active: a full-bleed editor on a
   *  child route is a different screen, not the list. */
  notActiveOn?: string[];
}

export interface NavGroup {
  label: string;
  items: NavItem[];
}

/**
 * The sidebar, as a list rather than one component per destination.
 *
 * Grouped by scope: the current project's screens, then the current
 * organisation's, then the person's own account.
 */
export const navGroups: NavGroup[] = [
  {
    label: "Project",
    items: [
      { label: "Overview", path: ROUTES.overview, icon: Gauge },
      { label: "Sessions", path: ROUTES.sessions, icon: ListChecks },
      { label: "Agents", path: ROUTES.agents, icon: Bot },
      { label: "Environments", path: ROUTES.environments, icon: Box },
      { label: "Secrets", path: ROUTES.secrets, icon: KeyRound },
      { label: "Files", path: ROUTES.files, icon: Paperclip },
      { label: "Usage", path: ROUTES.usage, icon: BarChart3 },
    ],
  },
  {
    label: "Organisation",
    items: [
      { label: "Projects", path: ROUTES.projects, icon: FolderKanban },
      { label: "Members", path: ROUTES.organisationMembers, icon: Users },
      { label: "Model providers", path: ROUTES.modelProviders, icon: BrainCircuit },
      { label: "Compute providers", path: ROUTES.computeProviders, icon: Server },
      { label: "MCP connections", path: ROUTES.mcpConnections, icon: Plug },
      { label: "Skill bundles", path: ROUTES.skillBundles, icon: Package },
    ],
  },
  {
    label: "Account",
    items: [{ label: "Account", path: ROUTES.account, icon: UserRound }],
  },
];

/** A destination is active on its own path and anything nested under it. */
export function isNavItemActive(pathname: string, item: NavItem): boolean {
  if (item.notActiveOn?.some((p) => pathname === p || pathname.startsWith(`${p}/`))) {
    return false;
  }
  return pathname === item.path || pathname.startsWith(`${item.path}/`);
}
