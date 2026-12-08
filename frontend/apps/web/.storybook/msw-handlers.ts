import type { RequestHandler } from 'msw'
import { resourceHandlers } from '../src/preview/handlers'

// Baseline handlers shared by every story: every resource with its base
// fixtures. A story that sets `parameters.msw.handlers` replaces all of them,
// because Storybook replaces arrays when it merges parameters; a story that
// still needs the rest spreads `baselineHandlers` after its own.
export const baselineHandlers: RequestHandler[] = resourceHandlers()
