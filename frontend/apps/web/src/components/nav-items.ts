import { BarChart3, BookOpen, Bot, Box, Building2, File, House, KeyRound, ListChecks, Plug, Settings, type LucideIcon } from "lucide-react";
import { ROUTES, type RoutePath } from "@/lib/routes";

/** The lists the sidebar counts. */
export type NavCountKey = "agents" | "sessions" | "environments" | "secrets" | "files" | "mcpConnections" | "skillBundles";

export interface NavItem {
  label: string;
  path: RoutePath;
  icon: LucideIcon;
  count?: NavCountKey;
}

export interface NavGroup {
  label: string;
  items: NavItem[];
}

/** The sidebar, grouped by scope: the current project's screens, then the
 *  current organisation's. What belongs to the person is in the footer. */
export const navGroups: NavGroup[] = [
  {
    label: "Project",
    items: [
      { label: "Home", path: ROUTES.home, icon: House },
      { label: "Agents", path: ROUTES.agents, icon: Bot, count: "agents" },
      { label: "Sessions", path: ROUTES.sessions, icon: ListChecks, count: "sessions" },
      { label: "Environments", path: ROUTES.environments, icon: Box, count: "environments" },
      { label: "Secrets", path: ROUTES.secrets, icon: KeyRound, count: "secrets" },
      { label: "Files", path: ROUTES.files, icon: File, count: "files" },
      { label: "Usage", path: ROUTES.usage, icon: BarChart3 },
      { label: "Project settings", path: ROUTES.projectSettings, icon: Settings },
    ],
  },
  {
    label: "Organisation",
    items: [
      { label: "MCP connections", path: ROUTES.mcpConnections, icon: Plug, count: "mcpConnections" },
      { label: "Skills", path: ROUTES.skills, icon: BookOpen, count: "skillBundles" },
      { label: "Organisation settings", path: ROUTES.organisationSettings, icon: Building2 },
    ],
  },
];

export const apiTokensItem: NavItem = { label: "API tokens", path: ROUTES.apiTokens, icon: KeyRound };

/** A destination is active on its own path and anything nested under it. */
export function isNavItemActive(pathname: string, item: NavItem): boolean {
  return pathname === item.path || pathname.startsWith(`${item.path}/`);
}
