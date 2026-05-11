# Phase 10: Design System + Auth Pages - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-05-11
**Phase:** 10-design-system-auth-pages
**Areas discussed:** Token replacement strategy, Sidebar nav layout shift, Auth page rebuild scope, Logo / branding asset

---

## Token Replacement Strategy

### Q1: How should the CSS token replacement work?

| Option | Description | Selected |
|--------|-------------|----------|
| Swap in-place (recommended) | Replace all oklch values in globals.css with Soft Precision hex/values directly. One file to maintain, clean break. Dark mode tokens get a new Soft Precision dark variant. | ✓ |
| CSS layer override | Keep the existing variable names as aliases and add a Soft Precision @layer or @theme override on top. Preserves shadcn component compatibility but adds complexity. | |
| Clean regenerate from DESIGN.md | Delete globals.css token block entirely, regenerate from DESIGN.md as the single source of truth — including new variable names. | |

**User's choice:** Swap in-place (recommended)
**Notes:** Clean break preferred. Single file to maintain.

---

### Q2: What happens to dark mode in the token swap?

| Option | Description | Selected |
|--------|-------------|----------|
| New Soft Precision dark mode (recommended) | Define a dark mode with dimmed Electric Blue, off-black background, and dark surface tokens to match Soft Precision's inverse-surface (#303031) and inverse-on-surface values. | ✓ |
| Drop dark mode for now | Remove dark mode support — DESIGN.md only defines a light palette. | |
| Keep existing dark mode tokens | Only update light mode to Soft Precision; leave dark mode unchanged. | |

**User's choice:** New Soft Precision dark mode (recommended)

---

### Q3: How should the Soft Precision tokens map to CSS variable names?

| Option | Description | Selected |
|--------|-------------|----------|
| Map to existing shadcn vars (recommended) | Update existing shadcn variable names (--primary, --background, --card, --border, etc.) to point to Soft Precision values. shadcn components continue working with no markup changes. | ✓ |
| New variable names, update all components | Introduce new Soft Precision variable names (--sp-primary, etc.) and update all component JSX. | |
| Claude decides | You decide the variable naming strategy. | |

**User's choice:** Map to existing shadcn vars (recommended)
**Notes:** Preserves shadcn compatibility — no markup changes needed in 30+ component files.

---

## Sidebar Nav Layout Shift

### Q1: How should the left sidebar be positioned?

| Option | Description | Selected |
|--------|-------------|----------|
| Fixed left sidebar + content offset (recommended) | Fixed left sidebar (position: fixed, full height) with main content offset by sidebar width. | ✓ |
| Sticky sidebar in flex layout | Sticky sidebar inside a flex layout. | |
| CSS grid body layout | CSS grid at the body level — grid-cols-[240px_1fr]. | |

**User's choice:** Fixed left sidebar + content offset (recommended)

---

### Q2: How should the sidebar behave on mobile?

| Option | Description | Selected |
|--------|-------------|----------|
| Hamburger + off-canvas drawer (recommended) | Sidebar collapses to a hamburger menu that opens as an off-canvas drawer (slide-in from left). | |
| Bottom nav bar on mobile | Sidebar collapses to a bottom navigation bar with icon-only links. | ✓ |
| Desktop only, top bar on mobile | Sidebar is desktop-only; simple top bar on mobile. | |

**User's choice:** Bottom nav bar on mobile
**Notes:** Icon-only bottom nav on mobile. Main content takes full width with no offset.

---

### Q3: Should the sidebar appear on auth pages (login/register)?

| Option | Description | Selected |
|--------|-------------|----------|
| No sidebar on auth pages (recommended) | Auth pages get no sidebar — full-screen centered card layout as shown in the mock. | ✓ |
| Minimal sidebar (logo only) | Auth pages show a minimal sidebar with just the logo, no nav links. | |
| Full sidebar on auth pages | Auth pages show the full sidebar. | |

**User's choice:** No sidebar on auth pages (recommended)
**Notes:** Use Next.js `(auth)` route group to exclude sidebar via layout nesting.

---

## Auth Page Rebuild Scope

### Q1: How should the auth page rebuild be scoped?

| Option | Description | Selected |
|--------|-------------|----------|
| Keep logic, rebuild markup only (recommended) | Keep all form logic (zod schema, react-hook-form, BFF fetch, error handling) and rebuild only the JSX markup to match the Soft Precision mock. | ✓ |
| Full rewrite | Full rewrite from scratch. | |
| Extract to hook, new page components | Extract form logic to a custom hook, then build new page components that use the hook. | |

**User's choice:** Keep logic, rebuild markup only (recommended)

---

### Q2: Which register fields should Phase 10 implement?

| Option | Description | Selected |
|--------|-------------|----------|
| Add mock fields (first/last name, pw toggle, hint) | Add fields shown in the mock — requires schema changes and potentially BFF route handler changes. | |
| Current fields only, new visual style | Keep username/email/password — only restyle to match Soft Precision card. | ✓ |
| Add pw toggle only | Add only the password visibility toggle; skip first/last name split. | |

**User's choice:** Current fields only, new visual style
**Notes:** Defers first/last name and pw toggle to a future polish pass.

---

### Q3: Should "Remember me" and "Forgot password?" be added to login?

| Option | Description | Selected |
|--------|-------------|----------|
| Add Remember me + Forgot password link (recommended) | Login page adds "Remember me" checkbox and "Forgot password?" link (placeholder). | |
| Keep it minimal — no extra login elements | Login page is just email + password + Sign In. | ✓ |
| Add Remember me only | Add "Remember me" only; skip "Forgot password?" | |

**User's choice:** Keep it minimal — no extra login elements
**Notes:** No backend for either feature. Clean minimal form preferred.

---

## Logo / Branding Asset

### Q1: How should logoecho.svg be used in the app?

| Option | Description | Selected |
|--------|-------------|----------|
| Inline SVG component (recommended) | Import as an inline SVG React component. Allows CSS color control (currentColor for dark mode). | ✓ |
| next/image static file | Use as a static file via next/image. | |
| Text-only wordmark | Text-only branding — the logo mark is the wordmark in Playfair Display. | |

**User's choice:** Inline SVG component (recommended)
**Notes:** currentColor control important for dark mode adaptation.

---

### Q2: Should the rebrand be full (metadata, page titles) or UI strings only?

| Option | Description | Selected |
|--------|-------------|----------|
| Full rebrand to Editorial Echo (recommended) | Update app title and page metadata (<title>, og:title) to "Editorial Echo" throughout. | ✓ |
| UI strings only, keep <title> unchanged | Update only visible UI strings; leave page <title> as is. | |
| No title changes needed | App is already titled correctly. | |

**User's choice:** Full rebrand to Editorial Echo (recommended)
**Notes:** Replaces every instance of "The Daily Discourse" across the frontend.

---

## Claude's Discretion

- Exact CSS variable values for shadcn `--muted`, `--secondary`, `--accent`, `--popover` slots (mapping from Soft Precision's extended neutral scale)
- Dark mode exact token mapping beyond the inverse-surface values
- Sidebar width (approximately 240px — exact value Claude's call)
- Bottom nav icon choices and breakpoint for sidebar → bottom nav switch
- Vote semantic tokens (`--vote-up-active`, `--vote-down-active`) — update to align with Soft Precision

## Deferred Ideas

- First + last name fields on register page — no backend support currently
- Password visibility toggle — future polish pass
- "Remember me" checkbox — no extended session backend
- "Forgot password?" flow — requires email/SMTP infrastructure
- Search bar in sidebar — Phase 11 decision (home feed defines search placement)
- DM unread badge on sidebar nav item — Phase 14 (Messaging Inbox)
