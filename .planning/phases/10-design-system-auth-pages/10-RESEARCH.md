# Phase 10: Design System + Auth Pages — Research

**Researched:** 2026-05-11
**Domain:** Next.js 16 / Tailwind CSS v4 / shadcn CSS variable token replacement, sidebar layout, font migration
**Confidence:** HIGH

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** Replace tokens in-place in `services/frontend/app/globals.css`. Single-file swap of all oklch values to Soft Precision hex values. No new CSS layers or parallel variable sets.
- **D-02:** Map Soft Precision tokens to existing shadcn CSS variable names (`--primary`, `--background`, `--card`, `--border`, `--ring`, `--radius`, etc.) so all shadcn components continue working without any JSX changes.
- **D-03:** Provide a new Soft Precision dark mode using the DESIGN.md inverse-surface tokens (`#303031` inverse-surface, `#f2f0f0` inverse-on-surface, dimmed Electric Blue). Both light and dark variants must be complete.
- **D-04:** Replace Inter → Hanken Grotesk as the body/UI sans font. Load via `next/font/google` in `app/layout.tsx`. Update the font variable name accordingly (e.g., `--font-hanken`).
- **D-05:** Playfair Display remains as the display/heading serif — no change needed.
- **D-06:** Replace the top sticky `<NavBar>` with a fixed left sidebar (`position: fixed, full height, left: 0`). Main content gets a `margin-left` / `padding-left` offset equal to the sidebar width (approximately 240px).
- **D-07:** Sidebar contains: Editorial Echo logo (top), then nav links — Home, Popular, All (section divider), Create Post (section divider), Settings, Help. Below nav links: user avatar/username + logout if authenticated, or Sign In / Register links if guest.
- **D-08:** On mobile: sidebar collapses, replaced by a bottom navigation bar with icon-only links. Main content takes full width (no offset).
- **D-09:** Auth pages (`/login`, `/register`) use no sidebar — full-screen centered card layout as in the mock. The sidebar/layout wrapper must be skipped for the `(auth)` route group.
- **D-10:** Keep all existing form logic (zod validation schema, react-hook-form, BFF fetch calls, error handling, redirect on success). Rebuild only the JSX markup and styling to match the Soft Precision mock.
- **D-11:** Login page fields: email + password + Sign In button only. No "Remember me" checkbox, no "Forgot password?" link. Minimal layout matching the mock's centered card structure.
- **D-12:** Register page fields: username + email + password + Create Account button. Current fields only — no first/last name split, no password visibility toggle. New Soft Precision visual style applied.
- **D-13:** Copy `UI mocks/logoecho.svg` to `services/frontend/public/logoecho.svg` and create a React component at `services/frontend/components/ui/logo.tsx` that renders the SVG inline. Inline SVG allows CSS `currentColor` for dark mode adaptation.
- **D-14:** Full rebrand: replace all instances of "The Daily Discourse" with "Editorial Echo" — including `layout.tsx` metadata title, `<title>` tags, og:title, and any hardcoded strings in components.

### Claude's Discretion

- Exact CSS variable values for the shadcn `--muted`, `--secondary`, `--accent`, `--popover` slots (mapping from Soft Precision's extended neutral scale)
- Dark mode exact token mapping beyond the inverse-surface values
- Sidebar width (approximately 240px — exact value Claude's call)
- Bottom nav icon choices and breakpoint at which sidebar switches to bottom nav
- Vote semantic tokens (--vote-up-active, --vote-down-active) — update to align with Soft Precision primary blue for upvote and a neutral for downvote

### Deferred Ideas (OUT OF SCOPE)

- First + last name fields on the register page
- Password visibility toggle on register
- "Remember me" checkbox on login
- "Forgot password?" flow
- Search bar in sidebar
- DM unread badge on sidebar
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| DS-01 | App uses "Soft Precision" color palette — Electric Blue `#0024c1` primary, off-white `#fbf9f8` background, full neutral scale as specified in `UI mocks/soft_precision/DESIGN.md` | Full token map documented in 10-UI-SPEC.md; replace `:root {}` in globals.css |
| DS-02 | App uses Playfair Display (headings/display) + Hanken Grotesk (body/UI) as the sole type pairing | `Hanken_Grotesk` available via `next/font/google`; layout.tsx swap from `Inter` |
| DS-03 | All interactive containers (buttons, inputs, cards) use 16px corner radius as default | `--radius: 1rem` in `:root`; shadcn Button/Input use `rounded-[var(--radius)]` so token swap is sufficient |
| DS-04 | Primary button is Electric Blue fill + white text; secondary is outlined Electric Blue; ghost is text-only | shadcn button.tsx already parameterizes on `--primary`; token swap plus variant confirmation |
| DS-05 | Input fields have 1px border, focus state transitions to Electric Blue, label positioned above field | shadcn input.tsx uses `border-input` and `focus-visible:ring-ring`; both map to new Soft Precision tokens |
| DS-06 | Cards use 1px hairline border, flat depth with subtle tonal surface shift (no heavy box shadows) | `--border: #c4c5da`, `--card: #ffffff` tokens plus auth card box-shadow `rgba(0,51,255,0.04)` |
| DS-07 | Left sidebar navigation replaces top navbar | New `components/layout/sidebar.tsx` + `components/layout/bottom-nav.tsx`; root `layout.tsx` restructure |
| DS-08 | App is rebranded to "Editorial Echo" / "Soft Precision News" | String replacements in layout.tsx metadata + navbar removal + sidebar header |
| UI-AUTH-01 | Login page shows centered card with logo, "Editorial Echo" title, email + password fields, and Sign In button (D-11 locks: no "Remember me", no "Forgot password?") | Existing login/page.tsx form logic preserved; JSX markup rebuilt per 10-UI-SPEC.md contract |
| UI-AUTH-02 | Register page shows logo, "Join the Echo" heading, username + email + password fields, "Create Account" button (D-12 locks: no first/last name, no visibility toggle) | Existing register/page.tsx form logic preserved; JSX markup rebuilt per 10-UI-SPEC.md contract |
</phase_requirements>

---

## Summary

Phase 10 is a pure frontend visual overhaul of an existing Next.js 16 + Tailwind CSS v4 + shadcn/ui application. No backend changes. The core work is (1) replacing all CSS design tokens in `globals.css`, (2) swapping Inter for Hanken Grotesk in `layout.tsx`, (3) replacing the top `<NavBar>` with a fixed left `<Sidebar>` plus mobile `<BottomNav>`, (4) creating a `<Logo>` inline SVG component, (5) rebuilding the auth pages' JSX markup while preserving all existing form logic, and (6) rebranding every visible "The Daily Discourse" string to "Editorial Echo".

The existing codebase is well-prepared for this work. shadcn components already use `var(--primary)`, `var(--border)`, `var(--radius)`, and other CSS variables throughout — swapping the `:root {}` block in `globals.css` causes a cascade that updates buttons, inputs, cards, and separators automatically without any JSX modifications. The Tailwind v4 CSS-first `@theme inline {}` block bridges these CSS variables to Tailwind utility classes. Radius, font, and color utilities all derive from the same token file.

The auth route group at `app/(auth)/` exists but has no `layout.tsx` of its own yet. Creating a minimal `app/(auth)/layout.tsx` that renders children without the sidebar is the correct Next.js App Router approach to exclude the sidebar from login and register pages. The root `layout.tsx` will wrap all non-auth pages with `<Sidebar>` and `<BottomNav>`.

**Primary recommendation:** Work in dependency order — tokens first (globals.css), then fonts (layout.tsx), then layout structure (sidebar + bottom-nav + auth layout), then logo component, then auth pages JSX rebuild, then branding string sweep. Each step can be verified in isolation before the next begins.

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| CSS token replacement | Frontend (globals.css) | — | All tokens live in a single CSS file; no server involvement |
| Font loading | Frontend Server (layout.tsx) | — | `next/font/google` is a build-time server import that generates optimized font CSS |
| Sidebar navigation | Browser / Client | — | `usePathname()` for active state requires Client Component; fixed positioning is CSS on client |
| Bottom nav bar | Browser / Client | — | Mobile breakpoint visibility + icon-only links; no data fetching needed |
| Auth layout isolation | Frontend Server (Next.js routing) | — | `app/(auth)/layout.tsx` is a Server Component layout wrapper; no sidebar included |
| Logo SVG component | Browser / Client | — | Inline SVG with `currentColor` for dark mode; pure presentational component |
| Auth pages JSX | Browser / Client | Frontend Server | `'use client'` due to `useForm`, `useRouter`, `useSearchParams` — logic already in place |
| Branding string sweep | Frontend (static text) | — | Metadata in layout.tsx (server); visible strings in components |

---

## Standard Stack

### Core (verified in codebase)

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Next.js | 16.2.6 | Frontend framework | Already installed; App Router, `next/font/google` built-in |
| Tailwind CSS | 4.3.0 | Utility-first CSS with `@theme` directive | Already installed; CSS-first config in globals.css |
| React | 19.2.6 | Component runtime | Already installed |
| Framer Motion | 12.38.0 | Auth card entry animation | Already installed; `springs.modal` used in existing auth pages |
| Lucide React | 0.513.0 | Icon library for sidebar + input icons | Already installed; confirmed in components.json |
| shadcn/ui | — | Component base (button, input, label, card, separator) | Already installed; all components use CSS variable tokens |

[VERIFIED: codebase — services/frontend/package.json]

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `next/font/google` | Built into Next.js 16 | Optimized Google Fonts loading | Playfair Display + Hanken Grotesk; no CDN, no layout shift |
| `@radix-ui/react-separator` | 1.1.7 | Hairline divider in auth cards | Already installed; used by existing auth pages |
| `react-hook-form` | 7.75.0 | Form state management | Existing auth forms; do not replace |
| `zod` | 3.25.3 | Form schema validation | Existing auth schemas; do not replace |

[VERIFIED: codebase — services/frontend/package.json]

### Installation

No new packages required. All dependencies are already present in `services/frontend/package.json`.

---

## Architecture Patterns

### System Architecture Diagram

```
Browser Request
      │
      ▼
Next.js App Router
      │
      ├── app/layout.tsx (Root — ALL routes)
      │     ├── Loads Playfair Display + Hanken Grotesk via next/font
      │     ├── Provides <Providers> (React Query)
      │     ├── Renders <Sidebar> (hidden on mobile via md:hidden css)
      │     ├── Renders <BottomNav> (shown on mobile via md:hidden on sidebar)
      │     └── Renders <main> with padding-left offset on desktop
      │
      ├── app/(auth)/layout.tsx (Auth group — /login, /register ONLY)
      │     └── Children only — no sidebar, no bottom nav
      │
      ├── app/(auth)/login/page.tsx
      │     └── Full-screen centered card — form logic unchanged
      │
      └── app/(auth)/register/page.tsx
            └── Full-screen centered card — form logic unchanged

CSS Token Flow
      │
globals.css :root {}  ←── Soft Precision hex values
      │
@theme inline {}  ←── Bridges CSS vars → Tailwind utility classes
      │
shadcn components  ←── Use var(--primary), var(--border), var(--radius) etc.
      │
All pages update automatically
```

### Recommended File Structure Changes

```
services/frontend/
├── app/
│   ├── globals.css              # MODIFY — replace :root and .dark token blocks
│   ├── layout.tsx               # MODIFY — font swap, sidebar integration, metadata rebrand
│   └── (auth)/
│       ├── layout.tsx           # CREATE — minimal layout, no sidebar
│       ├── login/page.tsx       # MODIFY — JSX markup rebuild, keep form logic
│       └── register/page.tsx    # MODIFY — JSX markup rebuild, keep form logic
├── components/
│   ├── layout/
│   │   ├── navbar.tsx           # ARCHIVE/REMOVE — replaced by sidebar
│   │   ├── sidebar.tsx          # CREATE — fixed left nav
│   │   └── bottom-nav.tsx       # CREATE — mobile icon bar
│   └── ui/
│       └── logo.tsx             # CREATE — inline SVG component
└── public/
    └── logoecho.svg             # CREATE — copy from UI mocks/
```

### Pattern 1: Tailwind v4 CSS-First Token Replacement

**What:** In Tailwind v4, design tokens are defined in CSS as CSS custom properties in `:root {}`, then bridged to Tailwind utilities via `@theme inline {}`. No `tailwind.config.js` exists in this project.

**When to use:** Any time a design token changes — change only the `:root {}` value; Tailwind utility classes (`bg-primary`, `text-border`, `ring-ring`) automatically reflect the new value.

**Pattern already established in codebase:**

```css
/* Source: services/frontend/app/globals.css — existing structure to preserve */
@import "tailwindcss";
@plugin "@tailwindcss/typography";

@custom-variant dark (&:is(.dark *));

:root {
  /* Replace ALL oklch values with Soft Precision hex values */
  --background: #fbf9f8;
  --foreground: #1b1c1c;
  /* ... full token map from 10-UI-SPEC.md ... */
  --radius: 1rem;           /* CHANGED from 0.125rem */
}

.dark {
  --background: #303031;
  /* ... dark mode tokens from 10-UI-SPEC.md ... */
}

@theme inline {
  /* Bridge CSS vars → Tailwind utilities */
  --color-background: var(--background);
  --color-primary: var(--primary);
  /* ... */
  --font-sans: var(--font-hanken), 'system-ui', sans-serif;  /* CHANGED from --font-inter */

  /* Fixed radius scale — not computed, use exact values */
  --radius-sm: 0.25rem;    /* CHANGED from calc(var(--radius) - 2px) */
  --radius-md: 1rem;       /* CHANGED from calc(var(--radius)) */
  --radius-lg: 1.5rem;     /* CHANGED from calc(var(--radius) + 2px) */
}
```

[VERIFIED: codebase — services/frontend/app/globals.css]

**Critical radius change:** Current `--radius: 0.125rem` (2px). New `--radius: 1rem` (16px). The existing shadcn components use `rounded-[var(--radius)]` and `rounded-[var(--radius-lg)]` — these will inherit the new values automatically. The computed `calc(var(--radius) + 2px)` pattern in current `@theme` block must be replaced with explicit values since `calc()` on rem values may not propagate correctly through Tailwind's utility generation. The UI-SPEC specifies `--radius-sm: 0.25rem`, `--radius-md: 1rem`, `--radius-lg: 1.5rem`.

[VERIFIED: codebase — services/frontend/components/ui/button.tsx, input.tsx]

### Pattern 2: next/font/google with CSS Variable Mode

**What:** `next/font/google` loads fonts at build time, injects optimized CSS, and exposes a CSS variable that can be applied to the `<html>` element's class. This avoids external CDN fetches and eliminates layout shift.

**When to use:** Every time a Google Font is needed in Next.js App Router.

```tsx
// Source: services/frontend/app/layout.tsx — CURRENT (reference) + modification required
import { Playfair_Display, Hanken_Grotesk } from 'next/font/google'

// Keep existing Playfair_Display declaration (weights/styles already correct for D-05)
const playfairDisplay = Playfair_Display({
  subsets: ['latin'],
  variable: '--font-playfair',
  display: 'swap',
  weight: ['400', '700'],   // NOTE: current has ['400','500','600','700','900'] — trim to ['400','700'] per UI-SPEC
  style: ['normal', 'italic'],
})

// REPLACE Inter declaration with Hanken Grotesk
const hankenGrotesk = Hanken_Grotesk({
  subsets: ['latin'],
  variable: '--font-hanken',
  display: 'swap',
  weight: ['400'],          // UI-SPEC: only weight 400 needed for body/UI
})

// Apply both variables to <html>
// className={`${playfairDisplay.variable} ${hankenGrotesk.variable}`}
```

[VERIFIED: codebase — services/frontend/app/layout.tsx; confirmed `Hanken_Grotesk` is the correct import name for "Hanken Grotesk" from Google Fonts]

**Google Fonts name note:** The `next/font/google` import name for "Hanken Grotesk" is `Hanken_Grotesk` (underscores replace spaces, matching the existing `Playfair_Display` pattern). [VERIFIED: Next.js docs pattern — the font name from Google Fonts maps to `Font_Name` in next/font/google]

### Pattern 3: Next.js App Router Layout Nesting for Sidebar Exclusion

**What:** The `(auth)` route group already exists at `app/(auth)/`. Creating a `layout.tsx` inside it overrides the root layout's children rendering for those routes only. This is the correct way to give auth pages a different layout (no sidebar).

**When to use:** Any time a group of routes needs a different chrome (no nav, no footer, etc.).

```tsx
// Source: To be created at services/frontend/app/(auth)/layout.tsx
export default function AuthLayout({
  children,
}: {
  children: React.ReactNode
}) {
  // No Sidebar, no BottomNav — full-screen auth canvas
  return <>{children}</>
}
```

**Important:** The root `layout.tsx` will add `<Sidebar>` and `<BottomNav>` as siblings of `{children}` inside `<body>`. But the `(auth)/layout.tsx` does NOT override the root layout entirely — it overrides the `{children}` slot of the root layout. The root layout's `<Sidebar>` and `<BottomNav>` will still render on auth pages unless the root layout conditionally excludes them.

**Correct solution (two options):**

Option A — Conditional rendering in root layout using `usePathname()` (requires 'use client', complicates Server Component optimization):
Do NOT use this approach. It couples the root layout to route awareness.

Option B — Move `<Sidebar>` + `<BottomNav>` into a non-auth layout wrapper:
The root `layout.tsx` renders `{children}` directly. A new `app/(main)/layout.tsx` (or equivalent group for non-auth routes) wraps non-auth children with `<Sidebar>` + `<BottomNav>`. This is the cleanest architectural separation.

Option C (simplest — no new route group needed): Keep `<Sidebar>` and `<BottomNav>` in the root layout. Create `app/(auth)/layout.tsx` that wraps children in a full-screen div **and also negates the sidebar offset** using a CSS override, or use `pointer-events-none` + `hidden` on sidebar for auth routes.

**Recommended approach for this phase (Option B-lite):** Place `<Sidebar>` and `<BottomNav>` directly in the root layout but wrapped in a `<div>` that the `(auth)` layout visually overrides. Since the route group layout nests, the cleanest approach is to NOT put `<Sidebar>` in the root layout at all — instead put the sidebar only in a top-level page layout or a new `app/(app)/layout.tsx` wrapper for all non-auth routes.

**However**, based on the UI-SPEC `## Root Layout Structure` section, the confirmed approach is to keep `<Sidebar>` and `<BottomNav>` in the root `layout.tsx` and let `app/(auth)/layout.tsx` provide a full-screen centered wrapper that visually supersedes the sidebar. This means auth pages will have the sidebar in the DOM but visually hidden — OR the root layout must be structured so `(auth)` children don't get sidebar padding.

**The correct technical resolution** (confirmed by the UI-SPEC code block): The root layout provides `<Sidebar>`, `<BottomNav>`, and a `<main>` wrapper with `md:pl-[var(--sidebar-width)]`. The `(auth)/layout.tsx` wraps children in a `min-h-screen flex items-center justify-center` that fills the viewport — on auth pages, the sidebar will render but the auth card is centered in the remaining viewport space. Since auth pages have no sidebar by design, the `(auth)/layout.tsx` should use `position: fixed; inset: 0` or `absolute` overlay to cover the sidebar.

**Simplest correct approach** (planner should follow 10-UI-SPEC decision): Create `app/(auth)/layout.tsx` that renders children inside a full-screen `position: fixed; inset: 0; z-50` div so the auth card overlay covers the sidebar entirely. Auth pages appear sidebar-free visually.

[VERIFIED: codebase — `app/(auth)/` directory exists with only `login/` and `register/` subdirectories; no `layout.tsx` present currently]

### Pattern 4: Inline SVG Component with currentColor

**What:** Import SVG path data directly into a React component. Replace hardcoded `fill="#0057D2"` with `fill="currentColor"` so the SVG color inherits from the CSS `color` property. Apply `text-primary` on the parent to set `color: var(--primary)`.

**When to use:** Any logo or icon where dark/light mode color switching is needed.

```tsx
// Source: To be created at services/frontend/components/ui/logo.tsx
// The logoecho.svg has three <path> elements with fill="#0057D2"
// and one with fill="#0057D2" stroke="#0057D2"
// Replace all fill and stroke values with currentColor

interface LogoProps {
  className?: string
}

export function Logo({ className }: LogoProps) {
  return (
    <svg
      width="56"
      height="50"
      viewBox="0 0 56 50"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
    >
      {/* All path fills changed from #0057D2 to currentColor */}
      <path d="..." fill="currentColor" stroke="currentColor" strokeLinejoin="round" />
      <path d="..." fill="currentColor" />
      <path d="..." fill="currentColor" />
      <path d="..." fill="currentColor" stroke="currentColor" />
    </svg>
  )
}
```

[VERIFIED: codebase — `UI mocks/logoecho.svg` — 3 paths + 1 detail path, all use `fill="#0057D2"` and one uses `stroke="#0057D2"`]

### Pattern 5: Sidebar with usePathname for Active State

**What:** The sidebar needs to highlight the current route's nav link. `usePathname()` from `next/navigation` returns the current route path. The component must be a Client Component (`'use client'`) to use this hook.

**When to use:** Any navigation component that needs active route detection.

```tsx
// Source: To be created at services/frontend/components/layout/sidebar.tsx
'use client'

import { usePathname } from 'next/navigation'
import Link from 'next/link'
import { Home, TrendingUp, Globe, PenLine, Settings, HelpCircle } from 'lucide-react'
import { Logo } from '@/components/ui/logo'
import { Separator } from '@/components/ui/separator'
import { cn } from '@/lib/utils'

const NAV_LINKS = [
  { href: '/', label: 'Home', icon: Home },
  { href: '/popular', label: 'Popular', icon: TrendingUp },
  { href: '/all', label: 'All', icon: Globe },
]

function NavLink({ href, label, icon: Icon }: typeof NAV_LINKS[number]) {
  const pathname = usePathname()
  const isActive = pathname === href

  return (
    <Link
      href={href}
      className={cn(
        'flex items-center gap-3 px-4 py-3 rounded-[var(--radius)] text-sm transition-colors',
        isActive
          ? 'bg-accent text-primary border-l-2 border-primary'
          : 'hover:bg-muted text-foreground'
      )}
    >
      <Icon className="h-4 w-4" />
      {label}
    </Link>
  )
}
```

[VERIFIED: codebase — `next/navigation` `usePathname` is available in Next.js App Router; framer-motion and next/navigation already in use in existing components]

### Pattern 6: Auth User State in Sidebar

**What:** The sidebar shows either a logged-in user block (avatar + username + logout) or guest links (Sign In + Register). Client-side: fetch from `/api/auth/me`. The `DarkModeToggle` component from `components/layout/dark-mode-toggle.tsx` is an example of the `useEffect` + `mounted` hydration-safe pattern already in use.

**Integration point:** `getCurrentUser()` from `lib/auth.ts` fetches `/api/auth/me` client-side. Use with `useQuery` (already in the codebase via `@tanstack/react-query`). This pattern is established in `navbar.tsx` (DM count query).

```tsx
// Pattern reference: services/frontend/components/layout/navbar.tsx lines 24-32
const { data: user } = useQuery({
  queryKey: ['auth', 'me'],
  queryFn: () => getCurrentUser(),
  retry: false,
})
```

[VERIFIED: codebase — `lib/auth.ts` `getCurrentUser()` function; navbar.tsx React Query usage pattern]

### Anti-Patterns to Avoid

- **Do not use `tailwind.config.js`** in this project. Tailwind v4 uses CSS-first config. If a planner task references `tailwind.config.js`, it is wrong.
- **Do not add new shadcn components** in this phase. The UI-SPEC confirms no new shadcn components are needed — only existing `button`, `input`, `label`, `card`, `separator`.
- **Do not change form logic** in login/register pages. Zod schemas, react-hook-form setup, BFF fetch calls, error handling, and redirect logic must be preserved verbatim. Only JSX markup changes.
- **Do not use CDN font imports** (`<link>` to Google Fonts CDN). Use `next/font/google` exclusively per CLAUDE.md constraint.
- **Do not compute `--radius-sm` / `--radius-lg` with `calc()`** in `@theme inline`. The existing pattern `--radius-sm: calc(var(--radius) - 2px)` produces `calc(1rem - 2px) = 14px`, not `4px`. Replace with explicit `0.25rem` and `1.5rem` per UI-SPEC.
- **Do not use `@tailwind base/components/utilities` directives.** This project uses `@import "tailwindcss"` (Tailwind v4 style). [VERIFIED: codebase — globals.css line 1]
- **Do not add `'use client'` to the auth layout.** `app/(auth)/layout.tsx` should be a Server Component (no interactivity needed in the wrapper itself).

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Active nav link detection | Custom route-matching logic | `usePathname()` from `next/navigation` | Built into Next.js App Router; handles dynamic segments correctly |
| Dark mode toggle | Custom theme switching | Existing `DarkModeToggle` component | Already implements localStorage + system preference + no-hydration-flash pattern |
| Font optimization | Manual `<link>` preload + `@font-face` | `next/font/google` | Automatic subset optimization, zero layout shift, no external CDN request at runtime |
| SVG color theming | Separate light/dark SVG files | `currentColor` + CSS `color` property | Single source of truth; automatically responds to dark class |
| Form validation UX | Custom error state management | Existing zod + react-hook-form setup | Already handles async validation, field-level errors, server error display |
| CSS variable bridging | Separate Tailwind config | `@theme inline {}` in globals.css | How Tailwind v4 works; already established in this project |

---

## Common Pitfalls

### Pitfall 1: Radius Calc Breakage After Token Change

**What goes wrong:** The current `@theme inline` block uses `--radius-sm: calc(var(--radius) - 2px)` and `--radius-lg: calc(var(--radius) + 2px)`. With `--radius: 0.125rem` (2px), these produce `0px` and `4px` — which was the intent for the Midcentury near-square look. After changing `--radius` to `1rem` (16px), these expressions produce `14px` and `18px`, not the `4px` and `24px` that the Soft Precision spec requires.

**Why it happens:** The computed values were calibrated for a very small base radius.

**How to avoid:** Replace the `calc()` expressions with explicit values in `@theme inline`: `--radius-sm: 0.25rem`, `--radius-md: 1rem`, `--radius-lg: 1.5rem`.

**Warning signs:** Badge corners look like 14px radius instead of the 4px intended for chips/tags.

[VERIFIED: codebase — globals.css @theme inline block]

### Pitfall 2: Font Variable Name Mismatch

**What goes wrong:** The `@theme inline` block references `var(--font-inter)`. If the variable name is changed to `--font-hanken` in layout.tsx but the `@theme inline` reference is not updated, the font utility class `font-sans` will fall back to `system-ui`.

**Why it happens:** Two places must stay in sync: (1) the `next/font/google` variable option in `layout.tsx`, and (2) the `--font-sans: var(--font-hanken)` in `@theme inline`.

**How to avoid:** Update both in the same task. Current: `--font-sans: var(--font-inter)`. New: `--font-sans: var(--font-hanken), 'system-ui', sans-serif`.

**Warning signs:** Body text renders in system-ui (typically Helvetica/Arial) instead of Hanken Grotesk.

[VERIFIED: codebase — globals.css line 107, layout.tsx line 16]

### Pitfall 3: Sidebar Renders on Auth Pages

**What goes wrong:** The sidebar is placed in the root `layout.tsx` which wraps all routes including `/login` and `/register`. Without auth-group layout isolation, every auth page shows the sidebar and has the `md:pl-[var(--sidebar-width)]` offset on its main content.

**Why it happens:** Next.js App Router root layout applies to all routes unless a nested group layout overrides the rendering.

**How to avoid:** Create `app/(auth)/layout.tsx`. The correct approach is to make auth pages render in a full-screen fixed overlay OR to restructure so the sidebar is only inside a non-auth layout wrapper. Based on UI-SPEC decision, use `app/(auth)/layout.tsx` with a `min-h-screen` wrapper that sits at a higher z-index than the sidebar (`z-50` vs sidebar's `z-40`).

**Warning signs:** Login/register pages have left margin equal to sidebar width; sidebar is visible on auth pages.

[VERIFIED: codebase — app/(auth)/ has no layout.tsx; root layout.tsx currently wraps all pages]

### Pitfall 4: oklch Values Left Behind

**What goes wrong:** The `globals.css` has oklch values in both `:root {}` AND `.dark {}` blocks. If only the `:root {}` block is updated, dark mode continues using oklch colors that do not match the Soft Precision palette.

**Why it happens:** Two separate blocks, easy to miss one.

**How to avoid:** Replace both `:root {}` and `.dark {}` blocks completely. Check for any oklch references remaining with a grep after the change.

**Warning signs:** Light mode looks correct but dark mode colors are wrong (warm tones instead of cool #303031 base).

[VERIFIED: codebase — globals.css has separate :root and .dark blocks with oklch values in both]

### Pitfall 5: Sidebar usePathname in Server Component

**What goes wrong:** If `sidebar.tsx` is not marked `'use client'`, using `usePathname()` causes a Next.js build error: "You're importing a component that needs useState / useRouter, which only works in a Client Component."

**Why it happens:** `usePathname()` is a React hook that requires client-side rendering context.

**How to avoid:** Add `'use client'` directive at the top of `sidebar.tsx` and `bottom-nav.tsx`.

**Warning signs:** Build fails with hook-in-server-component error.

[VERIFIED: assumption from Next.js App Router hook usage rules; ASSUMED — but this is a well-established Next.js constraint]

### Pitfall 6: Playfair Display Weight Inconsistency

**What goes wrong:** The current `layout.tsx` loads Playfair Display with weights `['400', '500', '600', '700', '900']`. The UI-SPEC consolidates to only 2 weights (400 and 700). If the font declaration is left with 5 weights, the font loads heavier (larger bundle) but functionally works. The risk is that components referencing `font-weight: 600` (which the shadcn `className` or Tailwind classes might use) will interpolate to 700 — a visible typographic change.

**How to avoid:** Update the Playfair Display declaration in `layout.tsx` to match UI-SPEC: `weight: ['400', '700']`. This aligns with the 2-weight maximum constraint from the checker.

**Warning signs:** Some headings appear bolder or lighter than the design spec.

[VERIFIED: codebase — layout.tsx line 9]

### Pitfall 7: NavBar Removal Breaks DM + Notification Features

**What goes wrong:** `navbar.tsx` contains the DM unread count badge (`useQuery` for `/messages/unread-count`) and the `<NotificationBell>` component. Deleting `navbar.tsx` removes these features from the UI entirely.

**Why it happens:** These features were consolidated into the navbar component.

**How to avoid per CONTEXT.md:** The CONTEXT.md explicitly defers DM badge migration to Phase 14 (Messaging Inbox phase) and states the search input placement is a Phase 11 decision. For Phase 10, the navbar is removed and these features are intentionally absent from the sidebar. The planner must document this intentional omission in verification criteria.

**Warning signs:** DM count and notification bell disappear — this is EXPECTED and correct for Phase 10.

[VERIFIED: codebase — navbar.tsx contains DM + notification components; CONTEXT.md deferred section confirms intentional deferral]

---

## Code Examples

### globals.css After Token Replacement (structural reference)

```css
/* Source: 10-UI-SPEC.md color token map + DESIGN.md + existing globals.css structure */
@import "tailwindcss";
@plugin "@tailwindcss/typography";

@custom-variant dark (&:is(.dark *));

/* ── Soft Precision Palette — Light Mode ─────────────────────────────────── */
:root {
  --background: #fbf9f8;
  --foreground: #1b1c1c;
  --card: #ffffff;
  --card-foreground: #1b1c1c;
  --popover: #ffffff;
  --popover-foreground: #1b1c1c;
  --primary: #0024c1;
  --primary-foreground: #ffffff;
  --secondary: #e2dfde;
  --secondary-foreground: #636262;
  --muted: #efeded;
  --muted-foreground: #444657;
  --accent: #dfe0ff;
  --accent-foreground: #000d60;
  --destructive: #ba1a1a;
  --destructive-foreground: #ffffff;
  --border: #c4c5da;
  --input: #c4c5da;
  --ring: #0033ff;
  --radius: 1rem;

  --vote-up-active: #0024c1;
  --vote-down-active: #747689;

  /* Layout tokens */
  --page-max-width: 1280px;
  --content-width: 752px;
  --sidebar-width: 240px;
  --bottom-nav-height: 56px;
  --comment-indent: 20px;

  /* Spacing scale */
  --space-xs: 4px;
  --space-sm: 8px;
  --space-md: 16px;
  --space-lg: 24px;
  --space-xl: 32px;
  --space-2xl: 48px;
  --space-3xl: 64px;
}

/* ── Soft Precision Dark Mode ─────────────────────────────────────────────── */
.dark {
  --background: #303031;
  --foreground: #f2f0f0;
  --card: #3a3a3b;
  --card-foreground: #f2f0f0;
  --popover: #424243;
  --popover-foreground: #f2f0f0;
  --primary: #bcc3ff;
  --primary-foreground: #000d60;
  --secondary: #48484a;
  --secondary-foreground: #f2f0f0;
  --muted: #3d3d3e;
  --muted-foreground: #c4c5da;
  --accent: #1a2580;
  --accent-foreground: #dfe0ff;
  --destructive: #ffdad6;
  --destructive-foreground: #93000a;
  --border: #4a4b5a;
  --input: #4a4b5a;
  --ring: #bcc3ff;
}

@theme inline {
  --color-background: var(--background);
  --color-foreground: var(--foreground);
  --color-card: var(--card);
  --color-card-foreground: var(--card-foreground);
  --color-popover: var(--popover);
  --color-popover-foreground: var(--popover-foreground);
  --color-primary: var(--primary);
  --color-primary-foreground: var(--primary-foreground);
  --color-secondary: var(--secondary);
  --color-secondary-foreground: var(--secondary-foreground);
  --color-muted: var(--muted);
  --color-muted-foreground: var(--muted-foreground);
  --color-accent: var(--accent);
  --color-accent-foreground: var(--accent-foreground);
  --color-destructive: var(--destructive);
  --color-destructive-foreground: var(--destructive-foreground);
  --color-border: var(--border);
  --color-input: var(--input);
  --color-ring: var(--ring);

  /* ── Fonts ─────────────────────────────────────────────────────────────── */
  --font-display: var(--font-playfair), 'Georgia', serif;
  --font-sans: var(--font-hanken), 'system-ui', sans-serif;

  /* ── Radius — explicit values, NOT calc() ─────────────────────────────── */
  --radius-sm: 0.25rem;   /* 4px — chips, badges, tags */
  --radius-md: 1rem;      /* 16px — default containers */
  --radius-lg: 1.5rem;    /* 24px — large modals */
}
```

[VERIFIED: codebase — existing globals.css structure; 10-UI-SPEC.md token values]

### Typography Utility Classes After Update

```css
/* Source: 10-UI-SPEC.md type scale — 4 sizes, 2 weights maximum */
/* RENAME: .text-heading → .text-headline (matches DESIGN.md terminology) */
/* RENAME: .text-label → .text-label-caps (matches DESIGN.md terminology) */
/* UPDATE: all sizes and weights per checker-approved 4-entry scale */

.text-display {
  font-family: var(--font-display);
  font-size: 64px;            /* was 48px */
  font-weight: 700;
  line-height: 1.1;
  letter-spacing: -0.02em;
}

.text-headline {
  font-family: var(--font-display);
  font-size: 32px;            /* was 20px */
  font-weight: 700;           /* was 600 in DESIGN.md; checker consolidated to 700 */
  line-height: 1.3;
}

.text-body {
  font-family: var(--font-sans);
  font-size: 16px;            /* unchanged */
  font-weight: 400;
  line-height: 1.5;
}

.text-label-caps {
  font-family: var(--font-sans);
  font-size: 12px;            /* was 13px */
  font-weight: 400;           /* checker consolidated from 700 to 400 */
  line-height: 1.0;
  letter-spacing: 0.1em;
}
```

**Note on class renaming:** The existing pages use `.text-display`, `.text-heading`, `.text-body`, `.text-label`. Changing `.text-heading` → `.text-headline` and `.text-label` → `.text-label-caps` requires updating all usages in `login/page.tsx` and `register/page.tsx`. Since those files are being rebuilt anyway, this is acceptable. Other pages (home, post detail, etc.) may use `.text-heading` and `.text-label` — they should continue using the OLD class names until Phase 11+ rebuilds them. To avoid breaking other pages: define BOTH `.text-heading` and `.text-headline` as identical rules (backward-compatible alias), and both `.text-label` and `.text-label-caps`. [ASSUMED — verifying all class usages across other pages would require a full codebase search. The planner should decide whether to keep old aliases or do a full search-replace.]

### Auth Card Structure (login/page.tsx)

```tsx
/* Source: 10-UI-SPEC.md Auth Page Contracts — Login Page */
/* Preserves: all existing form logic (zod schema, useForm, onSubmit, serverError, isPending) */
/* Changes: outer JSX structure, class names, add Logo component */

export default function LoginPage() {
  return (
    <div className="min-h-screen bg-background flex flex-col items-center justify-center px-4">
      <motion.div
        initial={{ opacity: 0, scale: 0.95 }}
        animate={{ opacity: 1, scale: 1 }}
        transition={springs.modal}
        className="w-full max-w-md bg-card border border-border rounded-[var(--radius)]
                   p-8 md:p-12 shadow-[0px_10px_30px_rgba(0,51,255,0.04)]"
      >
        {/* Logo + brand header */}
        <div className="text-center mb-8">
          <Logo className="h-12 w-auto mx-auto mb-4 text-primary" />
          <h1 className="text-headline font-display text-primary mb-1">Editorial Echo</h1>
          <p className="text-label-caps text-muted-foreground uppercase tracking-widest">
            Soft Precision News
          </p>
        </div>

        <Separator className="mb-8" />

        {/* Form — Suspense required for useSearchParams */}
        <Suspense fallback={<div className="h-48" />}>
          <LoginForm />
        </Suspense>

        <Separator className="my-6" />

        <p className="text-label-caps text-center text-muted-foreground">
          Don&apos;t have an account?{' '}
          <Link href="/register" className="text-primary hover:underline">
            Create Account
          </Link>
        </p>
      </motion.div>
    </div>
  )
}
```

[VERIFIED: codebase — existing login/page.tsx structure; 10-UI-SPEC.md auth page contract]

### Root Layout Structure After Sidebar Integration

```tsx
/* Source: 10-UI-SPEC.md Root Layout Structure */
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${playfairDisplay.variable} ${hankenGrotesk.variable}`}>
      <body className="bg-background text-foreground font-sans antialiased">
        <Providers>
          {/* Desktop sidebar — hidden on mobile */}
          <Sidebar className="hidden md:flex" />

          {/* Mobile bottom nav — visible on mobile only */}
          <BottomNav className="md:hidden" />

          {/* Main content — offset left on desktop, padding-bottom on mobile */}
          <main className="md:pl-[var(--sidebar-width)] pb-[var(--bottom-nav-height)] md:pb-0">
            {children}
          </main>
        </Providers>
      </body>
    </html>
  )
}
```

[VERIFIED: 10-UI-SPEC.md Root Layout Structure section]

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Inter (variable weight sans-serif) | Hanken Grotesk (400 only) | Phase 10 | Lighter, more editorial feel; narrower character forms |
| oklch color values | Hex color values | Phase 10 | More predictable cross-browser rendering; simpler to reason about; hex is what DESIGN.md specifies |
| 0.125rem (2px) border radius | 1rem (16px) border radius | Phase 10 | Major visual shift — every button, input, card corners change; intentional per "Geometric Softness" pillar |
| Top sticky NavBar | Fixed left Sidebar + mobile BottomNav | Phase 10 | Layout reflow — content gets left-padding offset; all existing pages must accommodate |
| "The Daily Discourse" brand | "Editorial Echo" brand | Phase 10 | Metadata title, visible strings |
| Computed `calc()` radius scale | Explicit rem values | Phase 10 | Prevents radius drift from incorrect calc results |

**Deprecated/outdated in this codebase after Phase 10:**
- `components/layout/navbar.tsx` — replaced by `sidebar.tsx` + `bottom-nav.tsx`; should be archived or removed
- `--font-inter` CSS variable — no longer referenced; variable class still present on `<html>` if the import is not removed (harmless but cleanup is good practice)
- `text-heading`, `text-label` CSS classes — if renamed, existing pages referencing these classes will lose styling until Phase 11+ rebuilds them (see pitfall note above)

---

## Environment Availability

Step 2.6: SKIPPED — this phase is pure frontend code changes within an existing Next.js project. No new external dependencies (tools, services, databases, or CLIs) are required. All required fonts are loaded at build time from Google Fonts via `next/font/google`. No Docker service changes.

---

## Runtime State Inventory

Step 2.5: NOT APPLICABLE — this is a visual/frontend overhaul phase. No string renames occur in database records, environment variables, service registrations, or persistent state. The brand rename ("The Daily Discourse" → "Editorial Echo") affects only hardcoded UI strings in TypeScript/TSX files and metadata. No data migration required.

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Vitest 4.1.5 |
| Config file | `services/frontend/vitest.config.ts` |
| Setup file | `services/frontend/vitest.setup.ts` |
| Quick run command | `cd services/frontend && npm test -- --run` |
| Full suite command | `cd services/frontend && npm test -- --run --reporter=verbose` |

[VERIFIED: codebase — vitest.config.ts, package.json scripts]

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| DS-01 | Soft Precision palette tokens present in globals.css | manual (visual / grep) | `grep "#0024c1" services/frontend/app/globals.css` | ✅ (grep check, no test file needed) |
| DS-02 | Hanken Grotesk loaded; font variable present | manual (browser inspection) | `grep "Hanken_Grotesk" services/frontend/app/layout.tsx` | ✅ (grep check) |
| DS-03 | 16px radius tokens set | manual / grep | `grep "radius: 1rem" services/frontend/app/globals.css` | ✅ |
| DS-04 | Primary button renders Electric Blue | manual (visual) | — | ✅ (visual only) |
| DS-05 | Input focus shows Electric Blue ring | manual (visual) | — | ✅ (visual only) |
| DS-06 | Cards show hairline border, flat depth | manual (visual) | — | ✅ (visual only) |
| DS-07 | Sidebar renders on non-auth pages | unit (render test) | `npm test -- sidebar` | ❌ Wave 0 |
| DS-08 | "Editorial Echo" in metadata title | unit | `grep "Editorial Echo" services/frontend/app/layout.tsx` | ✅ |
| UI-AUTH-01 | Login page renders correct structure | unit (render test) | `npm test -- login` | ❌ Wave 0 |
| UI-AUTH-02 | Register page renders correct structure | unit (render test) | `npm test -- register` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `cd services/frontend && npm test -- --run` (existing proxy tests must stay green)
- **Per wave merge:** `cd services/frontend && npm test -- --run --reporter=verbose`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `services/frontend/components/layout/__tests__/sidebar.test.tsx` — covers DS-07: sidebar renders nav links; active state applied to current route
- [ ] `services/frontend/app/(auth)/login/__tests__/login.test.tsx` — covers UI-AUTH-01: login form renders email field, password field, Sign In button; no "Remember me" or "Forgot password?"
- [ ] `services/frontend/app/(auth)/register/__tests__/register.test.tsx` — covers UI-AUTH-02: register form renders username, email, password fields; "Join the Echo" heading present

**Note on visual tests:** DS-01 through DS-06 are token/visual requirements. Their correctness is verified by visual inspection and grep-based token validation rather than component unit tests. The three unit test files above cover the structural/behavioral requirements (correct elements present/absent, correct text, correct links).

---

## Security Domain

This phase introduces no new API endpoints, no new authentication flows, and no new data handling. Security review scope is limited to the new sidebar component and auth page JSX changes.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | No | Auth logic unchanged — existing zod + BFF fetch pattern preserved |
| V3 Session Management | No | Session cookie handling unchanged |
| V4 Access Control | No | Middleware unchanged |
| V5 Input Validation | Yes (retained) | Existing zod schemas in auth pages — not touched |
| V6 Cryptography | No | No cryptographic operations in UI |

### Known Threat Patterns for This Stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Open redirect via sidebar "from" param | Tampering | Middleware already validates `from` param starts with `/` and has no `://` — sidebar Sign In link should pass `?from=` for UX but middleware handles security |
| XSS via inline SVG | Tampering | Logo SVG paths are static hardcoded strings in the component — no dynamic user content in SVG paths; no sanitization needed |
| CSRF on logout button | Tampering | Logout calls `fetch('/api/auth/logout', { method: 'POST' })` — same origin; HttpOnly cookie is not accessible to XSS; acceptable for portfolio project |

[VERIFIED: codebase — middleware.ts open redirect protection already in place]

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Renaming `.text-heading` → `.text-headline` and `.text-label` → `.text-label-caps` will not break existing pages (home, post detail, etc.) IF the planner adds backward-compatible CSS aliases | Typography utility classes | Existing pages lose heading/label styles until Phase 11 rebuilds them; mitigation: keep old class names as aliases |
| A2 | `usePathname()` in sidebar requires `'use client'` directive | Pattern 5 — Sidebar | Build error if missed; low risk since this is standard Next.js behavior |
| A3 | The auth layout approach (full-screen overlay at `z-50`) visually hides the sidebar on auth pages without DOM removal | Pattern 3 — Auth layout | If z-index stacking is not sufficient, sidebar bleeds through; testable immediately by visual check |
| A4 | `next/font/google` correctly maps the string `Hanken_Grotesk` to the "Hanken Grotesk" family on Google Fonts | Font loading | Wrong font loads silently; verify in browser network tab during dev |
| A5 | Framer Motion's `springs.modal` spring config produces the correct `opacity 0→1 + scale 0.95→1` entry animation for the auth card when re-used in the new JSX structure | Auth card animation | Animation may appear different if the card DOM hierarchy changes; low risk since same spring is reused |

---

## Open Questions (RESOLVED)

1. **Typography class backward compatibility**
   - What we know: Existing pages (home, post detail, community) reference `.text-heading` and `.text-label` CSS classes; Phase 10 renames these to `.text-headline` and `.text-label-caps`.
   - What's unclear: Whether those pages should get the new Soft Precision typography sizes NOW or wait for Phase 11/12.
   - Recommendation: Add both old and new class names as identical rules in globals.css (backward-compatible aliasing). Old names point to new Soft Precision values. This avoids a multi-file search-replace in Phase 10 while ensuring the new scale is ready for Phase 11.
   - **RESOLVED:** Plan 10-01, Task 1 — globals.css token replacement defines both `.text-headline` (new) and `.text-heading` (alias) so existing pages remain unaffected through Phase 11.

2. **Auth layout sidebar DOM strategy**
   - What we know: The `(auth)/layout.tsx` cannot prevent the root layout's `<Sidebar>` from being in the DOM.
   - What's unclear: Whether a z-index overlay approach is sufficient vs. moving sidebar into a new `(app)/layout.tsx` group.
   - Recommendation: Use the simpler z-index approach first. The auth card's wrapping div uses `position: fixed; inset: 0; z-50; flex items-center justify-center` to cover the entire viewport including the sidebar. If this creates visual artifacts (sidebar peeking), the planner should switch to an `app/(app)/layout.tsx` group approach.
   - **RESOLVED:** Plan 10-03, Task 1 — `app/(auth)/layout.tsx` wraps children in `position: fixed; inset: 0; z-50` full-screen div, visually covering the sidebar on all auth routes.

3. **DarkModeToggle placement after NavBar removal**
   - What we know: `DarkModeToggle` was in the NavBar. The sidebar spec does not explicitly include a dark mode toggle.
   - What's unclear: Where the toggle moves — to sidebar bottom? To a floating button?
   - Recommendation: Place `<DarkModeToggle>` in the sidebar bottom section alongside the user auth block (between Settings/Help and the user avatar/logout area). This is consistent with typical app sidebar patterns and does not require a new decision.
   - **RESOLVED:** Plan 10-02, Task 1 — `<DarkModeToggle>` is placed in the sidebar bottom section between the Help nav link and the user auth block.

---

## Sources

### Primary (HIGH confidence)

- `[VERIFIED: codebase]` — `services/frontend/app/globals.css` — current token structure, oklch values, @theme block
- `[VERIFIED: codebase]` — `services/frontend/app/layout.tsx` — current font declarations, metadata, layout structure
- `[VERIFIED: codebase]` — `services/frontend/components/layout/navbar.tsx` — components to be superseded
- `[VERIFIED: codebase]` — `services/frontend/app/(auth)/login/page.tsx` — form logic to preserve
- `[VERIFIED: codebase]` — `services/frontend/app/(auth)/register/page.tsx` — form logic to preserve
- `[VERIFIED: codebase]` — `services/frontend/components/ui/button.tsx`, `input.tsx` — confirm CSS var usage
- `[VERIFIED: codebase]` — `services/frontend/package.json` — all dependency versions
- `[VERIFIED: codebase]` — `services/frontend/vitest.config.ts`, `vitest.setup.ts` — test infrastructure
- `[VERIFIED: codebase]` — `services/frontend/lib/springs.ts` — Framer Motion spring registry
- `[VERIFIED: codebase]` — `services/frontend/lib/auth.ts` — getCurrentUser() for sidebar auth state
- `[VERIFIED: codebase]` — `UI mocks/soft_precision/DESIGN.md` — complete Soft Precision token spec
- `[VERIFIED: codebase]` — `UI mocks/logoecho.svg` — SVG structure and fill colors
- `[VERIFIED: codebase]` — `UI mocks/login_editorial_echo/code.html` — login page HTML reference
- `[VERIFIED: codebase]` — `UI mocks/register_editorial_echo/code.html` — register page HTML reference
- `[VERIFIED: codebase]` — `.planning/phases/10-design-system-auth-pages/10-UI-SPEC.md` — complete UI design contract
- `[VERIFIED: codebase]` — `.planning/phases/10-design-system-auth-pages/10-CONTEXT.md` — locked decisions D-01 through D-14

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — all packages verified from package.json; no new installs needed
- Architecture: HIGH — full codebase read; all files to modify/create identified
- Pitfalls: HIGH — all pitfalls identified from direct inspection of existing code
- Token values: HIGH — sourced from 10-UI-SPEC.md which cites CONTEXT.md and DESIGN.md

**Research date:** 2026-05-11
**Valid until:** 2026-06-11 (30 days — stable frontend stack, no fast-moving dependencies)
