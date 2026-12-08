// Brand-icon registry: slug to themed SVG art. `light` renders in light mode,
// `dark` in dark mode. A near-mono logo needs a contrasting variant so it stays
// legible on both surfaces.
import githubUrl from "@/assets/brand/github.svg";
import githubLightUrl from "@/assets/brand/github-light.svg";

export const BRAND_ICONS = {
  github: { light: githubUrl, dark: githubLightUrl },
} satisfies Record<string, { light: string; dark: string }>;

export type ProviderId = keyof typeof BRAND_ICONS;
