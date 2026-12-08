import type { Preview } from '@storybook/react-vite'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { addons } from 'storybook/preview-api'
import { mswLoader } from 'msw-storybook-addon/csf3'
import '../src/index.css'
import { baselineHandlers } from './msw-handlers'
import { applyTheme, THEMES, type Theme } from './theme'
import { setCurrentOrganisationId, setCurrentProjectId } from '../src/api/scope'
import { CurrentAccountProvider } from '../src/contexts/current-account-context'
import { CurrentOrganisationProvider } from '../src/contexts/current-organisation-context'
import { CurrentProjectProvider } from '../src/contexts/current-project-context'
import { PREVIEW_ORG_ID, PREVIEW_PROJECT_ID } from '../src/preview/respond'
import { SessionBadgeProvider } from '../src/contexts/session-badge-context'
import { ThemeProvider, THEME_STORAGE_KEY } from '../src/contexts/theme-provider'

// Driven off the globals channel rather than a decorator: decorators wrap
// stories only, so the Foundations MDX pages, which document the tokens the
// toggle exists to show, would never receive the class.
function applyThemeGlobal({ globals }: { globals?: { theme?: string } }) {
  const theme = globals?.theme
  if (theme) applyTheme(theme as Theme)
}

const channel = addons.getChannel()
channel.on('setGlobals', applyThemeGlobal)
channel.on('globalsUpdated', applyThemeGlobal)

interface RouterParameters {
  initialEntries?: string[]
  path?: string
}

const preview: Preview = {
  loaders: [mswLoader()],
  // The resource modules read the organisation and project from storage, so
  // every story starts scoped to the fixtures the baseline handlers serve.
  beforeEach: () => {
    setCurrentOrganisationId(PREVIEW_ORG_ID)
    setCurrentProjectId(PREVIEW_PROJECT_ID)
  },
  globalTypes: {
    theme: {
      description: 'Color theme',
      toolbar: {
        title: 'Theme',
        icon: 'mirror',
        items: [...THEMES],
        dynamicTitle: true,
      },
    },
  },
  initialGlobals: {
    theme: 'light',
  },
  decorators: [
    // Every story renders inside exactly one router: nesting a second one
    // throws, so a story never renders its own `MemoryRouter`. `parameters.router`
    // sets the entries a story starts on and, when it names a `path`, wraps the
    // story in a `Route` so hooks that read route params resolve.
    (Story, context) => {
      const { initialEntries, path } = (context.parameters.router ?? {}) as RouterParameters
      return (
        <MemoryRouter initialEntries={initialEntries}>
          {path ? (
            <Routes>
              <Route path={path} element={<Story />} />
            </Routes>
          ) : (
            <Story />
          )}
        </MemoryRouter>
      )
    },
    // Every story renders inside the same theme mechanism the app uses, so a
    // story never wraps its own `ThemeProvider`.
    (Story) => (
      <ThemeProvider
        storageKey={THEME_STORAGE_KEY}
        defaultTheme={document.documentElement.classList.contains('dark') ? 'dark' : 'light'}
      >
        <Story />
      </ThemeProvider>
    ),
    // Every story renders inside the same contexts the app uses, so a story
    // never wraps its own. With nothing stored the account renders signed
    // out, which is what a story not about auth wants to see. The
    // organisation and project contexts load the baseline handlers, so the
    // switchers render their populated state.
    (Story) => (
      <CurrentAccountProvider>
        <CurrentOrganisationProvider>
          <CurrentProjectProvider>
            <SessionBadgeProvider>
              <Story />
            </SessionBadgeProvider>
          </CurrentProjectProvider>
        </CurrentOrganisationProvider>
      </CurrentAccountProvider>
    ),
  ],
  parameters: {
    msw: baselineHandlers,
    options: {
      storySort: {
        order: ['Foundations', 'Primitives', 'Branded', 'Features', 'Pages'],
      },
    },
    controls: {
      matchers: {
        color: /(background|color)$/i,
        date: /Date$/i,
      },
    },
  },
};

export default preview;
