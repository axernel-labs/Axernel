import path from 'path'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitest/config'
import { playwright } from '@vitest/browser-playwright'
import { storybookTest } from '@storybook/addon-vitest/vitest-plugin'

const dirname = path.dirname(fileURLToPath(import.meta.url))

// Two projects: the jsdom unit suite, and every story run as a test in a real
// browser. `pnpm test:run` runs the unit project only, because it is the gate
// for every change; `pnpm test:stories` runs when stories change.
export default defineConfig({
  test: {
    // Vitest's exit-code check reads passWithNoTests off the root config, not
    // a project's own.
    passWithNoTests: true,
    projects: [
      {
        extends: './vite.config.ts',
        test: {
          name: 'unit',
          // Environment stays per-file via each spec's own @vitest-environment
          // pragma, not a project-wide default.
          include: ['src/**/*.{test,spec}.{ts,tsx}'],
          // jsdom has no layout engine, so the geometry APIs it omits are
          // stubbed here rather than guarded at every call site. See the file.
          setupFiles: ['./src/test-support/jsdom-globals.ts'],
          passWithNoTests: true,
        },
      },
      {
        extends: './vite.config.ts',
        plugins: [storybookTest({ configDir: path.join(dirname, '.storybook') })],
        optimizeDeps: { entries: ['src/**/*.stories.tsx', '.storybook/preview.tsx'] },
        test: {
          name: 'storybook',
          browser: {
            enabled: true,
            headless: true,
            provider: playwright(),
            instances: [{ browser: 'chromium' }],
            viewport: { width: 1440, height: 900 },
          },
          // A story renders in well under a second; this ceiling is only ever
          // reached when a loaded machine starves the browser.
          testTimeout: 30000,
        },
      },
    ],
  },
})
