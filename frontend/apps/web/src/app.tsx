import { BrowserRouter, Navigate, Outlet, Route, Routes, useLocation, useParams } from 'react-router-dom'
import { AppLayout } from '@/components/app-layout'
import { AccountGate } from '@/components/account-gate'
import { OrganisationGate } from '@/components/organisation-gate'
import { ProjectGate } from '@/components/project-gate'
import { ROUTES, projectMembersPath } from '@/lib/routes'
import { ConfirmProvider } from '@/components/branded'
import { Toaster } from '@/components/ui/toaster'
import { CurrentAccountProvider } from '@/contexts/current-account-context'
import { CurrentOrganisationProvider } from '@/contexts/current-organisation-context'
import { CurrentProjectProvider } from '@/contexts/current-project-context'
import { SessionBadgeProvider } from '@/contexts/session-badge-context'
import { ThemeProvider, THEME_STORAGE_KEY } from '@/contexts/theme-provider'
import { AccountPage } from '@/pages/account/account-page'
import { AgentDetailPage } from '@/pages/agents/agent-detail-page'
import { AgentEditorPage } from '@/pages/agents/agent-editor-page'
import { AgentsListPage } from '@/pages/agents/agents-list-page'
import { AuthCallbackPage } from '@/pages/auth/auth-callback-page'
import { CLIApprovalPage } from '@/pages/auth/cli-approval-page'
import { SignInPage } from '@/pages/auth/sign-in-page'
import { SignUpPage } from '@/pages/auth/sign-up-page'
import { ComputeProvidersPage } from '@/pages/compute-providers/compute-providers-page'
import { EnvironmentDetailPage } from '@/pages/environments/environment-detail-page'
import { EnvironmentEditorPage } from '@/pages/environments/environment-editor-page'
import { EnvironmentsListPage } from '@/pages/environments/environments-list-page'
import { FilesPage } from '@/pages/files/files-page'
import { MCPConnectionsPage } from '@/pages/mcp-connections/mcp-connections-page'
import { MCPConsentPage } from '@/pages/mcp-connections/mcp-consent-page'
import { ModelProvidersPage } from '@/pages/model-providers/model-providers-page'
import { NotFoundPage } from '@/pages/not-found-page'
import { OrganisationMembersPage } from '@/pages/organisation/organisation-members-page'
import { OverviewPage } from '@/pages/overview/overview-page'
import { ProjectMembersPage } from '@/pages/projects/project-members-page'
import { ProjectsPage } from '@/pages/projects/projects-page'
import { SecretsPage } from '@/pages/secrets/secrets-page'
import { NewSessionPage } from '@/pages/sessions/new-session-page'
import { SessionPage } from '@/pages/sessions/session-page'
import { SessionsListPage } from '@/pages/sessions/sessions-list-page'
import { SkillBundlesPage } from '@/pages/skill-bundles/skill-bundles-page'
import { UsagePage } from '@/pages/usage/usage-page'

/** The platform sends a failed GitHub sign-in to `/login?auth_error=...`. */
function LoginRedirect() {
  const { search } = useLocation()
  return <Navigate to={`${ROUTES.signIn}${search}`} replace />
}

/** A project's own address has one screen so far: its members. */
function ProjectRedirect() {
  const { projectId } = useParams()
  return <Navigate to={projectMembersPath(projectId!)} replace />
}

export function App() {
  return (
    <ThemeProvider defaultTheme="system" storageKey={THEME_STORAGE_KEY}>
      <CurrentAccountProvider>
        <SessionBadgeProvider>
          <BrowserRouter>
            <Routes>
              <Route path={ROUTES.signIn} element={<SignInPage />} />
              <Route path={ROUTES.signUp} element={<SignUpPage />} />
              <Route path={ROUTES.login} element={<LoginRedirect />} />
              <Route path={ROUTES.authCallback} element={<AuthCallbackPage />} />
              <Route path={ROUTES.cliAuthCallback} element={<AuthCallbackPage destination={ROUTES.cliApprove} />} />
              <Route path={ROUTES.cliApprove} element={<AccountGate><CLIApprovalPage /></AccountGate>} />
              <Route path={ROUTES.mcpConsent} element={<MCPConsentPage />} />
              <Route
                element={
                  <AccountGate>
                    <ConfirmProvider>
                      <CurrentOrganisationProvider>
                        <OrganisationGate>
                          <CurrentProjectProvider>
                            <AppLayout />
                          </CurrentProjectProvider>
                        </OrganisationGate>
                      </CurrentOrganisationProvider>
                    </ConfirmProvider>
                  </AccountGate>
                }
              >
                <Route index element={<Navigate to={ROUTES.overview} replace />} />

                <Route element={<ProjectGate><Outlet /></ProjectGate>}>
                  <Route path={ROUTES.overview} element={<OverviewPage />} />
                  <Route path={ROUTES.sessions} element={<SessionsListPage />} />
                  <Route path={ROUTES.newSession} element={<NewSessionPage />} />
                  <Route path={ROUTES.session} element={<SessionPage />} />
                  <Route path={ROUTES.agents} element={<AgentsListPage />} />
                  <Route path={ROUTES.newAgent} element={<AgentEditorPage />} />
                  <Route path={ROUTES.agent} element={<AgentDetailPage />} />
                  <Route path={ROUTES.editAgent} element={<AgentEditorPage />} />
                  <Route path={ROUTES.environments} element={<EnvironmentsListPage />} />
                  <Route path={ROUTES.newEnvironment} element={<EnvironmentEditorPage />} />
                  <Route path={ROUTES.environment} element={<EnvironmentDetailPage />} />
                  <Route path={ROUTES.editEnvironment} element={<EnvironmentEditorPage />} />
                  <Route path={ROUTES.secrets} element={<SecretsPage />} />
                  <Route path={ROUTES.files} element={<FilesPage />} />
                  <Route path={ROUTES.usage} element={<UsagePage />} />
                </Route>

                {/* Organisation screens. MCP authorizations belong to a
                      project: that screen reads `useCurrentProject()` and
                      shows them only when there is one. */}

                <Route path={ROUTES.projects} element={<ProjectsPage />} />
                <Route path={ROUTES.project} element={<ProjectRedirect />} />
                <Route path={ROUTES.projectMembers} element={<ProjectMembersPage />} />
                <Route path={ROUTES.organisation} element={<Navigate to={ROUTES.organisationMembers} replace />} />
                <Route path={ROUTES.organisationMembers} element={<OrganisationMembersPage />} />
                <Route path={ROUTES.modelProviders} element={<ModelProvidersPage />} />
                <Route path={ROUTES.computeProviders} element={<ComputeProvidersPage />} />
                <Route path={ROUTES.mcpConnections} element={<MCPConnectionsPage />} />
                <Route path={ROUTES.skillBundles} element={<SkillBundlesPage />} />
                <Route path={ROUTES.account} element={<AccountPage />} />
                <Route path="*" element={<NotFoundPage />} />
              </Route>
            </Routes>
          </BrowserRouter>
        </SessionBadgeProvider>
      </CurrentAccountProvider>
      <Toaster />
    </ThemeProvider>
  )
}
