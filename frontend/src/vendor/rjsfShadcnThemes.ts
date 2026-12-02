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

/* ---- App button primitives (Tailwind utilities do not reach the shadow tree) ---- */
@keyframes app-danger-nudge {
  0%, 100% { transform: translateX(0); }
  25% { transform: translateX(-2px); }
  75% { transform: translateX(2px); }
}

.app-icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  border-radius: calc(var(--radius) - 4px);
  background: transparent;
  color: var(--muted-foreground);
  cursor: pointer;
  transition: background-color 120ms, color 120ms;
}
.app-icon-btn:hover:not(:disabled) {
  background: color-mix(in oklab, var(--primary) 10%, transparent);
  color: var(--primary);
}
.app-icon-btn:focus-visible {
  outline: 2px solid var(--ring);
  outline-offset: 1px;
}
.app-icon-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.app-icon-btn[data-danger='true']:hover:not(:disabled) {
  animation: app-danger-nudge 280ms ease-in-out;
}

.app-ghost-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  min-height: 24px;
  padding: 3px 6px;
  border: 0;
  border-radius: calc(var(--radius) - 4px);
  background: transparent;
  color: var(--muted-foreground);
  font-size: 12px;
  cursor: pointer;
  transition: background-color 120ms, color 120ms;
}
.app-ghost-btn:hover:not(:disabled) {
  background: color-mix(in oklab, var(--primary) 10%, transparent);
  color: var(--primary);
}
.app-ghost-btn:focus-visible {
  outline: 2px solid var(--ring);
  outline-offset: 1px;
}
.app-ghost-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.app-secondary-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 32px;
  padding: 0 10px;
  border: 1px solid var(--input);
  border-radius: calc(var(--radius) - 2px);
  background: var(--background);
  color: var(--foreground);
  font-size: 13px;
  cursor: pointer;
  transition: background-color 120ms, border-color 120ms, color 120ms;
}
.app-secondary-btn:hover:not(:disabled) {
  border-color: color-mix(in oklab, var(--primary) 45%, var(--input));
  background: color-mix(in oklab, var(--primary) 8%, var(--background));
  color: var(--primary);
}
.app-secondary-btn:focus-visible {
  outline: 2px solid var(--ring);
  outline-offset: 1px;
}
.app-secondary-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.app-choice {
  transition: transform 120ms, box-shadow 120ms;
}
.app-choice:hover:not(:disabled) {
  transform: translateY(-1px);
}
.app-choice:focus-visible {
  outline: none;
  box-shadow: 0 0 0 2px var(--background), 0 0 0 4px var(--ring);
}
.app-choice:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.app-select-trigger {
  display: flex;
  width: 100%;
  height: 32px;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 0 10px;
  border: 1px solid var(--input);
  border-radius: var(--radius);
  background: var(--background);
  color: var(--foreground);
  font-size: 13px;
  cursor: pointer;
  transition: border-color 120ms, box-shadow 120ms;
}
.app-select-trigger:hover:not(:disabled) {
  border-color: color-mix(in oklab, var(--primary) 45%, var(--input));
}
.app-select-trigger:focus-visible {
  outline: none;
  border-color: var(--ring);
  box-shadow: 0 0 0 3px color-mix(in oklab, var(--ring) 30%, transparent);
}
.app-select-trigger:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

@media (prefers-reduced-motion: reduce) {
  .app-icon-btn[data-danger='true']:hover:not(:disabled) {
    animation: none;
  }
  .app-choice {
    transition: none;
  }
}
`
