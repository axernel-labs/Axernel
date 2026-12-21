import { BrowserRouter, Navigate, Outlet, Route, Routes, useLocation } from 'react-router-dom'
import { AppLayout } from '@/components/app-layout'
import { AccountGate } from '@/components/account-gate'
import { OrganisationGate } from '@/components/organisation-gate'
import { ProjectGate } from '@/components/project-gate'
import { PageColumn } from '@/components/page-column'
import { organisationSettingsPath, ROUTES } from '@/lib/routes'
import { ConfirmProvider } from '@/components/branded'
import { Toaster } from '@/components/ui/toaster'
import { CurrentAccountProvider } from '@/contexts/current-account-context'
import { CurrentOrganisationProvider } from '@/contexts/current-organisation-context'
import { CurrentProjectProvider } from '@/contexts/current-project-context'
import { ThemeProvider, THEME_STORAGE_KEY } from '@/contexts/theme-provider'
import { AccountPage } from '@/pages/account/account-page'
import { APITokensPage } from '@/pages/account/api-tokens-page'
import { AgentDetailPage } from '@/pages/agents/agent-detail-page'
import { AgentEditorPage } from '@/pages/agents/agent-editor-page'
import { AgentsListPage } from '@/pages/agents/agents-list-page'
import { AuthCallbackPage } from '@/pages/auth/auth-callback-page'
import { CLIApprovalPage } from '@/pages/auth/cli-approval-page'
import { SignInPage } from '@/pages/auth/sign-in-page'
import { SignUpPage } from '@/pages/auth/sign-up-page'
import { EnvironmentDetailPage } from '@/pages/environments/environment-detail-page'
import { EnvironmentEditorPage } from '@/pages/environments/environment-editor-page'
import { EnvironmentsListPage } from '@/pages/environments/environments-list-page'
import { FilesPage } from '@/pages/files/files-page'
import { MCPConnectionPage } from '@/pages/mcp-connections/mcp-connection-page'
import { MCPConnectionsPage } from '@/pages/mcp-connections/mcp-connections-page'
import { MCPConsentPage } from '@/pages/mcp-connections/mcp-consent-page'
import { NotFoundPage } from '@/pages/not-found-page'
import { HomePage } from '@/pages/overview/home-page'
import { SecretsPage } from '@/pages/secrets/secrets-page'
import { SessionPage } from '@/pages/sessions/session-page'
import { SessionsListPage } from '@/pages/sessions/sessions-list-page'
import { RunAgentPage } from '@/pages/sessions/run-agent-page'
import { OrganisationSettingsPage } from '@/pages/settings/organisation-settings-page'
import { ProjectSettingsPage } from '@/pages/settings/project-settings-page'
import { SkillsPage } from '@/pages/skill-bundles/skills-page'
import { UsagePage } from '@/pages/usage/usage-page'

/** To another address, with the query it came with. */
function RedirectWithQuery({ to }: { to: string }) {
  const { search } = useLocation()
  return <Navigate to={`${to}${search}`} replace />
}

export function App() {
  return (
    <ThemeProvider defaultTheme="dark" storageKey={THEME_STORAGE_KEY}>
      <CurrentAccountProvider>
        <BrowserRouter>
          <Routes>
            <Route path={ROUTES.signIn} element={<SignInPage />} />
            <Route path={ROUTES.signUp} element={<SignUpPage />} />
            {/* The platform sends a failed GitHub sign-in here with `?auth_error=`. */}
            <Route path={ROUTES.login} element={<RedirectWithQuery to={ROUTES.signIn} />} />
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
              <Route index element={<Navigate to={ROUTES.home} replace />} />

              {/* Addresses that moved, kept for links people saved. */}
              <Route path="/overview" element={<Navigate to={ROUTES.home} replace />} />
              <Route path="/sessions/new" element={<RedirectWithQuery to={ROUTES.runAgent} />} />
              <Route path="/test" element={<RedirectWithQuery to={ROUTES.runAgent} />} />
              <Route path="/skill-bundles" element={<RedirectWithQuery to={ROUTES.skills} />} />
              <Route path="/projects/*" element={<Navigate to={organisationSettingsPath('projects')} replace />} />
              <Route path="/organisation/*" element={<Navigate to={organisationSettingsPath('members')} replace />} />
              <Route path="/model-providers" element={<Navigate to={organisationSettingsPath('models')} replace />} />
              <Route path="/compute-providers" element={<Navigate to={organisationSettingsPath('compute')} replace />} />

              <Route element={<ProjectGate><Outlet /></ProjectGate>}>
                <Route path={ROUTES.newAgent} element={<AgentEditorPage />} />
                <Route path={ROUTES.editAgent} element={<AgentEditorPage />} />
                <Route path={ROUTES.runAgent} element={<RunAgentPage />} />
                <Route path={ROUTES.session} element={<SessionPage />} />

                <Route element={<PageColumn />}>
                  <Route path={ROUTES.home} element={<HomePage />} />
                  <Route path={ROUTES.agents} element={<AgentsListPage />} />
                  <Route path={ROUTES.agent} element={<AgentDetailPage />} />
                  <Route path={ROUTES.sessions} element={<SessionsListPage />} />
                  <Route path={ROUTES.environments} element={<EnvironmentsListPage />} />
                  <Route path={ROUTES.newEnvironment} element={<EnvironmentEditorPage />} />
                  <Route path={ROUTES.environment} element={<EnvironmentDetailPage />} />
                  <Route path={ROUTES.editEnvironment} element={<EnvironmentEditorPage />} />
                  <Route path={ROUTES.secrets} element={<SecretsPage />} />
                  <Route path={ROUTES.files} element={<FilesPage />} />
                  <Route path={ROUTES.usage} element={<UsagePage />} />
                  <Route path={ROUTES.projectSettings} element={<ProjectSettingsPage />} />
                </Route>
              </Route>

              {/* MCP authorizations belong to a project: the connection
                    screens show them only when there is one. */}
              <Route element={<PageColumn />}>
                <Route path={ROUTES.organisationSettings} element={<OrganisationSettingsPage />} />
                <Route path={ROUTES.mcpConnections} element={<MCPConnectionsPage />} />
                <Route path={ROUTES.mcpConnection} element={<MCPConnectionPage />} />
                <Route path={ROUTES.skills} element={<SkillsPage />} />
                <Route path={ROUTES.apiTokens} element={<APITokensPage />} />
                <Route path={ROUTES.account} element={<AccountPage />} />
                <Route path="*" element={<NotFoundPage />} />
              </Route>
            </Route>
          </Routes>
        </BrowserRouter>
      </CurrentAccountProvider>
      <Toaster />
    </ThemeProvider>
  )
}
