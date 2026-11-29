// The RJSF shadcn default sub-theme stylesheet, imported as a raw string.
//
// @rjsf/shadcn ships Tailwind v4 CSS (preflight + @layer theme/base/components/
// utilities + the shadcn CSS variables). Two problems prevent injecting it into
// the main document:
//
//   1. Tailwind v4 directives (@layer base/theme, @property, oklch, color-mix)
//      break this project's Tailwind v3 PostCSS pipeline.
//   2. The sub-theme defines the shadcn variables (--background/--foreground/
//      --primary/…) under :root and .dark — the SAME names this app's index.css
//      defines for the main UI. Injecting globally would override the app's
//      variables and recolor the sidebar/header/panels.
//
// So the default sub-theme CSS is injected inside a Shadow DOM that wraps only
// the RJSF form (see DynamicForm.tsx → ShadowFormHost). The shadow boundary
// contains the Tailwind v4 preflight + variable defs to the form area.
//
// Form/theme unification: the 9 non-default sub-themes and the FormThemePicker
// have been removed. The form now always uses the default sub-theme and follows
// the global light/dark toggle. To make the form's colors match the app exactly
// (the app uses neutral-gray HSL vars in index.css, while the default sub-theme
// uses its own oklch palette), an app-color override stylesheet is injected
// AFTER the default CSS, replacing the shadow's shadcn variables with the app's
// HSL values (wrapped in hsl() since the v4 utilities consume var(--x) directly,
// unlike the app's v3 utilities which wrap with hsl(var(--x))).
//
// Selector rewrite for shadow DOM:
//   - `:root{ --background: … }` (the shadcn color-variable block) → `:host{ … }`,
//     because :root inside a shadow tree does NOT match the shadow host; :host does.
//   - `.dark{ --background: … }` (the dark color-variable block) → `:host(.dark){ … }`,
//     so it applies only when the shadow host carries the .dark class.
//   - `:root,:host{ … }` (Tailwind theme tokens) is left alone — its :host half
//     already works in the shadow.
//
// Dark mode: ShadowFormHost mirrors <html>'s .dark class onto the shadow host
// element, so :host(.dark) flips the form's dark variant in lockstep with the app.

import defaultCss from './rjsf-shadcn-default.css?raw'

// Rewrite :root{} → :host{} and .dark{} → :host(.dark){} for shadow DOM use.
// Only matches the selector immediately before a `{`, so:
//   - `:root,:host{…}` (Tailwind theme tokens) is left alone — its :root is
//     followed by `,` not `{`.
//   - `.dark\:…{` (escaped Tailwind class names) is left alone — the `.dark`
//     there is followed by `\:` not `{`.
function rewriteForShadowDom(css: string): string {
  let out = css.replace(/(^|[^,]):root\{/g, '$1:host{')
  out = out.replace(/(^|[^\\])\.dark\{/g, '$1:host(.dark){')
  return out
}

let rewrittenDefaultCss: string | null = null

// The rewritten default sub-theme CSS (selectors rewritten for shadow DOM).
export function getShadcnDefaultSubThemeCss(): string {
  if (rewrittenDefaultCss) return rewrittenDefaultCss
  rewrittenDefaultCss = rewriteForShadowDom(defaultCss)
  return rewrittenDefaultCss
}

// App color override: replaces the shadow's shadcn variables with the app's
// runtime tokens. The app exposes its palette on <html> as --app-* aliases
// (see src/index.css), which inherit across the shadow boundary. This keeps the
// form in lockstep with the app theme AND with live previews (accent color /
// fonts are applied by writing --app-* on <html>, so the shadow form updates
// without re-injecting any CSS here).
export const appColorOverrideCss = `
:host{
  --background: var(--app-background);
  --foreground: var(--app-foreground);
  --card: var(--app-card);
  --card-foreground: var(--app-card-foreground);
  --popover: var(--app-popover);
  --popover-foreground: var(--app-popover-foreground);
  --primary: var(--app-primary);
  --primary-foreground: var(--app-primary-foreground);
  --secondary: var(--app-secondary);
  --secondary-foreground: var(--app-secondary-foreground);
  --muted: var(--app-muted);
  --muted-foreground: var(--app-muted-foreground);
  --accent: var(--app-accent);
  --accent-foreground: var(--app-accent-foreground);
  --destructive: var(--app-destructive);
  --destructive-foreground: var(--app-destructive-foreground);
  --border: var(--app-border);
  --input: var(--app-input);
  --ring: var(--app-ring);
  --radius: var(--app-radius);
  --font-sans: var(--app-font-sans);
  --font-mono: var(--app-font-mono);
  /* font-medium / font-semibold inside forms also follow the global font weight (see index.css) */
  --font-weight-medium: max(500, var(--app-font-weight));
  --font-weight-semibold: max(600, var(--app-font-weight));
  font-family: var(--app-font-sans);
  /* Tailwind v4 initializes this inside an @supports block that may not apply in
     WebView2 / shadow DOM. Without it, the .border utility sets border-style to
     the initial value (none) and borders disappear. */
  --tw-border-style: solid;
}
/* Extra fallback: make sure any element carrying the .border class actually
   renders a solid border, independent of the @layer properties initialization. */
.border {
  border-style: solid;
}

/* FieldTemplate renders field descriptions as
   "text-xs font-medium text-muted-foreground"; the font-medium utility pins
   the weight to 500 and hides the app's Font weight setting. Descriptions are
   body text, so let them inherit the base weight (labels/headings keep theirs). */
.text-muted-foreground {
  font-weight: inherit;
}
`
