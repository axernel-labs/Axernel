import { previewHandlers } from './handlers'

/**
 * Boots the browser preview (`VITE_PREVIEW=true pnpm dev`): the real app,
 * router, shell and pages, against a mocked network. Storybook judges
 * components; this judges the product in a browser with no backend running.
 */
export async function startPreview(): Promise<void> {
  const { setupWorker } = await import('msw/browser')
  const worker = setupWorker(...previewHandlers())

  // `onUnhandledRequest: 'bypass'` keeps Vite's own asset and HMR traffic out
  // of the console: only /api/v1 is mocked.
  await worker.start({
    onUnhandledRequest: 'bypass',
    quiet: true,
    serviceWorker: { url: '/mockServiceWorker.js' },
  })

  console.info(
    '%c preview ',
    'background:#191714;color:#F5F4F1;border-radius:4px',
    'mocked network, no backend required. Sign in as ada@example.com with the password "password".',
  )
}
