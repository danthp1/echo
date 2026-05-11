# Phase 10: Design System + Auth Pages - Context

**Gathered:** 2026-05-11
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 10 replaces the current Midcentury Editorial visual identity with the Soft Precision / Editorial Echo design system and rebuilds the login/register pages to match the mocks. This is a pure frontend visual overhaul — no new backend features, no API changes, no new Next.js pages.

Specifically:
- **Token overhaul:** Replace the oklch-based palette in `services/frontend/app/globals.css` with Soft Precision hex values (Electric Blue `#0024c1`, off-white `#fbf9f8`, full neutral scale from `UI mocks/soft_precision/DESIGN.md`). Map to existing shadcn CSS variable names. Provide a new Soft Precision dark mode.
- **Typography:** Swap Inter for Hanken Grotesk as body/UI sans font in `app/layout.tsx`. Playfair Display already in use for headings — keep it.
- **Radius:** Update `--radius` to 16px (1rem) and align `--radius-sm`, `--radius-lg`, etc. to the Soft Precision shape scale.
- **Left sidebar nav:** Replace the top sticky `<NavBar>` with a fixed left sidebar containing Home, Popular, All, Create Post, Settings, and Help links. App title: "Editorial Echo". On mobile: bottom navigation bar (icon-only links).
- **Auth pages:** Rebuild `app/(auth)/login/page.tsx` and `app/(auth)/register/page.tsx` markup to match the Soft Precision mock — keeping all existing form logic (zod, react-hook-form, BFF fetch). No sidebar on auth pages. Minimal (email + password + Sign In); no "Remember me" checkbox or "Forgot password?" link.
- **Logo:** Import `UI mocks/logoecho.svg` as an inline SVG React component (`components/ui/logo.tsx`). Used in sidebar header and auth page card.
- **Full rebrand:** Change "The Daily Discourse" → "Editorial Echo" in layout metadata, page titles, all visible UI strings.

**Not in this phase:** new backend features, new pages, first/last name fields on register, password visibility toggle, password reset flow, "Remember me" checkbox.

</domain>

<decisions>
## Implementation Decisions

### CSS Token Replacement
- **D-01:** Replace tokens **in-place** in `services/frontend/app/globals.css`. Single-file swap of all oklch values to Soft Precision hex values. No new CSS layers or parallel variable sets.
- **D-02:** Map Soft Precision tokens to **existing shadcn CSS variable names** (`--primary`, `--background`, `--card`, `--border`, `--ring`, `--radius`, etc.) so all shadcn components continue working without any JSX changes.
- **D-03:** Provide a **new Soft Precision dark mode** using the DESIGN.md inverse-surface tokens (`#303031` inverse-surface, `#f2f0f0` inverse-on-surface, dimmed Electric Blue). Both light and dark variants must be complete.

### Typography
- **D-04:** Replace **Inter → Hanken Grotesk** as the body/UI sans font. Load via `next/font/google` in `app/layout.tsx`. Update the font variable name accordingly (e.g., `--font-hanken`).
- **D-05:** Playfair Display remains as the display/heading serif — no change needed.

### Sidebar Navigation
- **D-06:** Replace the top sticky `<NavBar>` with a **fixed left sidebar** (`position: fixed, full height, left: 0`). Main content gets a `margin-left` / `padding-left` offset equal to the sidebar width (approximately 240px).
- **D-07:** Sidebar contains: Editorial Echo logo (top), then nav links — Home, Popular, All (section divider), Create Post (section divider), Settings, Help. Below nav links: user avatar/username + logout if authenticated, or Sign In / Register links if guest.
- **D-08:** On **mobile**: sidebar collapses, replaced by a **bottom navigation bar** with icon-only links. Main content takes full width (no offset).
- **D-09:** Auth pages (`/login`, `/register`) use **no sidebar** — full-screen centered card layout as in the mock. The sidebar/layout wrapper must be skipped for the `(auth)` route group.

### Auth Pages
- **D-10:** Keep all existing form logic (zod validation schema, react-hook-form, BFF fetch calls, error handling, redirect on success). Rebuild only the **JSX markup and styling** to match the Soft Precision mock.
- **D-11:** Login page fields: **email + password + Sign In button only**. No "Remember me" checkbox, no "Forgot password?" link. Minimal layout matching the mock's centered card structure.
- **D-12:** Register page fields: **username + email + password + Create Account button**. Current fields only — no first/last name split, no password visibility toggle. New Soft Precision visual style applied.

### Logo & Branding
- **D-13:** Copy `UI mocks/logoecho.svg` to `services/frontend/public/logoecho.svg` and create a React component at `services/frontend/components/ui/logo.tsx` that renders the SVG inline (using Next.js SVG import or inline JSX). Inline SVG allows CSS `currentColor` for dark mode adaptation.
- **D-14:** Full rebrand: replace all instances of "The Daily Discourse" with "Editorial Echo" — including `layout.tsx` metadata title, `<title>` tags, og:title, and any hardcoded strings in components.

### Claude's Discretion
- Exact CSS variable values for the shadcn `--muted`, `--secondary`, `--accent`, `--popover` slots (mapping from Soft Precision's extended neutral scale)
- Dark mode exact token mapping beyond the inverse-surface values (e.g., dark card surface, dark border tones)
- Sidebar width (approximately 240px — exact value Claude's call)
- Bottom nav icon choices and breakpoint at which sidebar switches to bottom nav
- Vote semantic tokens (--vote-up-active, --vote-down-active) — update to align with Soft Precision primary blue for upvote and a neutral for downvote

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Design System Spec
- `UI mocks/soft_precision/DESIGN.md` — Complete Soft Precision token spec: full color palette (hex), typography scale (Playfair Display + Hanken Grotesk), border radius scale, spacing. **Primary reference for all token values.**
- `UI mocks/soft_precision/code.html` — Tailwind config reference showing how Soft Precision tokens map to Tailwind classes. Read before writing globals.css.
- `UI mocks/soft_precision/screen.png` — Visual reference for the overall design system aesthetic.

### Auth Page Mocks
- `UI mocks/login_editorial_echo/screen.png` — Visual reference: centered card, Editorial Echo logo, email + password fields, Sign In button layout.
- `UI mocks/login_editorial_echo/code.html` — HTML/Tailwind implementation reference for the login page layout.
- `UI mocks/register_editorial_echo/screen.png` — Visual reference for the register page layout.
- `UI mocks/register_editorial_echo/code.html` — HTML/Tailwind implementation reference for the register page.

### Logo Asset
- `UI mocks/logoecho.svg` — The Editorial Echo SVG logo mark. Copy to `services/frontend/public/logoecho.svg` and create inline SVG component.

### Phase Requirements
- `.planning/ROADMAP.md` §Phase 10 — 5 success criteria (palette, fonts, radius/buttons, sidebar nav, auth pages)
- `.planning/REQUIREMENTS.md` — DS-01 through DS-08, UI-AUTH-01, UI-AUTH-02

### Existing Code to Modify
- `services/frontend/app/globals.css` — Current oklch tokens to be replaced in-place.
- `services/frontend/app/layout.tsx` — Font loading (Inter → Hanken Grotesk), metadata title rebrand, layout structure (NavBar removal, sidebar wrapper addition).
- `services/frontend/components/layout/navbar.tsx` — Remove or replace with sidebar component.
- `services/frontend/app/(auth)/login/page.tsx` — Existing login page with working form logic — markup rebuild only.
- `services/frontend/app/(auth)/register/page.tsx` — Existing register page with working form logic — markup rebuild only.

### Stack Constraints
- `CLAUDE.md` §Technology Stack — Tailwind CSS 4.3.0 (CSS-first config, `@import "tailwindcss"` entry point, no tailwind.config.js). Use `@theme` directive for custom tokens.
- `CLAUDE.md` §Frontend Libraries — next/font for all web fonts (no external CDN), shadcn/ui component base.

### Prior Phase Context
- `.planning/phases/09-next-js-frontend-design-system/09-CONTEXT.md` — D-01 through D-13: shadcn/ui component base, Framer Motion springs, BFF proxy pattern, Playfair Display, dark mode setup, Docker integration.

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `services/frontend/app/(auth)/login/page.tsx` — Zod schema, react-hook-form setup, BFF fetch, redirect logic, Suspense wrapper for useSearchParams. Keep all of this; replace only JSX markup.
- `services/frontend/app/(auth)/register/page.tsx` — Same — form logic is solid; rebuild only visual structure.
- `services/frontend/components/ui/` — Full shadcn component set (button, input, label, card, separator, etc.). All components use CSS var tokens — swapping globals.css updates them automatically without JSX changes.
- `services/frontend/components/layout/navbar.tsx` — Current top nav. Will be replaced by a new `components/layout/sidebar.tsx`. The search input and DM unread count badge logic may be migrated to the sidebar.
- `services/frontend/app/layout.tsx` — Wraps all pages with `<NavBar>`. Needs to: (1) swap Inter → Hanken Grotesk, (2) remove `<NavBar>`, (3) add `<Sidebar>` wrapper with content offset, (4) use `(auth)` route group to exclude sidebar on login/register.
- `services/frontend/app/globals.css` — Single file for all design tokens. Swap entire `:root {}` and `.dark {}` blocks.

### Established Patterns
- **Tailwind v4 CSS-first:** Tokens are defined in `@theme {}` inside globals.css. Tailwind v4 uses `@import "tailwindcss"` at the top, not `@tailwind base/components/utilities`. This pattern is already in place.
- **shadcn variable naming:** All interactive states use `--primary`, `--primary-foreground`, `--secondary`, `--muted`, `--accent`, `--destructive`, `--border`, `--ring`, `--radius`. Keep these names when mapping Soft Precision values.
- **Route group isolation:** `app/(auth)/` already exists as a route group. The sidebar can be excluded at the layout level by not wrapping `(auth)` children with the sidebar layout.
- **Framer Motion:** Springs pattern from Phase 9 — keep for auth page card entry animation and sidebar transition on mobile.

### Integration Points
- The fixed left sidebar changes the root `<body>` layout. The current `<body>` has no padding/offset. After Phase 10, `<body>` or the main wrapper needs `padding-left: var(--sidebar-width)` on desktop, `padding-bottom: var(--bottom-nav-height)` on mobile.
- The `(auth)` route group needs its own `layout.tsx` (or uses the root layout without the sidebar wrapper) — use Next.js layout nesting to exclude the sidebar.

</code_context>

<specifics>
## Specific Ideas

- **Soft Precision radius is 16px (1rem)** — this is a significant change from the current near-square `0.125rem` (2px). Every `rounded-[var(--radius)]` in the app will change visually. The DESIGN.md specifies this is intentional ("Geometric Softness" pillar).
- **Electric Blue `#0024c1`** is the primary — not `#0033ff` (which appears in DESIGN.md component docs as the button fill). Use `#0024c1` as `--primary` per the color table in DESIGN.md.
- **Hanken Grotesk** is a Google Font — available via `next/font/google`. Verify the exact font name string before implementing.
- **logoecho.svg** — the SVG file is at `UI mocks/logoecho.svg`. Must be copied to the frontend's public dir or imported as a module. Inline SVG component is preferred for CSS color control.
- **Editorial Echo** is the app name going forward — replace every instance of "The Daily Discourse" across the entire frontend.

</specifics>

<deferred>
## Deferred Ideas

- First + last name fields on the register page (from mock) — deferred, no backend support for separate first/last name fields currently
- Password visibility toggle on register — deferred, can be added in Phase 12/13 pass if desired
- "Remember me" checkbox on login — deferred, no backend extended session support
- "Forgot password?" flow — deferred, requires email/SMTP infrastructure
- Search bar in sidebar — if the current navbar's search input should move to the sidebar, that's a Phase 11 decision (home feed layout defines search placement)
- DM unread badge on sidebar — migrate from navbar to sidebar nav item in Phase 14 (Messaging Inbox phase)

</deferred>

---

*Phase: 10-Design-System-Auth-Pages*
*Context gathered: 2026-05-11*
