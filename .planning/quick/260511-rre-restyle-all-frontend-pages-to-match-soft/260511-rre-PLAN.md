---
phase: quick
plan: 260511-rre
type: execute
wave: 1
depends_on: []
files_modified:
  - services/frontend/app/page.tsx
  - services/frontend/app/r/page.tsx
  - services/frontend/app/r/[community]/page.tsx
  - services/frontend/app/u/[username]/page.tsx
  - services/frontend/app/inbox/page.tsx
  - services/frontend/app/search/page.tsx
  - services/frontend/app/r/[community]/submit/page.tsx
  - services/frontend/components/profile/profile-header.tsx
autonomous: true
---

<objective>
Restyle all frontend pages to match the soft midcentury editorial design established in the UI mocks and design system (Phase 10). The auth pages (login, register) are already styled correctly. The remaining pages need consistency: proper use of editorial typography (Playfair Display headlines, Hanken Grotesk body), warm off-white backgrounds, generous whitespace, subtle borders (no heavy shadows), magazine-like hierarchy, and editorial rules/separators between sections.

Purpose: Create visual cohesion across all pages so the app feels like one elegant midcentury print magazine (TIME/Life Magazine aesthetic) rather than a mix of styled and unstyled pages.

Output: All page components updated with consistent Soft Precision design tokens.
</objective>

<execution_context>
@services/frontend/app/globals.css (design tokens — DO NOT modify, use existing tokens)
@services/frontend/app/layout.tsx (root layout — DO NOT modify)
</execution_context>

<context>
Design system is already established:
- Fonts: `font-display` = Playfair Display (serif, for headlines), `font-sans` = Hanken Grotesk (for body/UI)
- Colors via CSS vars: `--background` (#fbf9f8 off-white), `--foreground` (#1b1c1c), `--card` (#ffffff), `--primary` (#0024c1 Electric Blue), `--muted` (#efeded), `--border` (#c4c5da)
- Typography classes: `.text-display` (64px serif bold), `.text-headline`/`.text-heading` (32px serif bold), `.text-body` (16px sans), `.text-label`/`.text-label-caps` (12px sans)
- Spacing: `--space-xs` through `--space-3xl`
- Radius: `var(--radius)` = 1rem for cards/buttons
- Layout: `--page-max-width` 1280px, `--content-width` 752px, 12-col grid pattern

UI mock references (from images):
- Home: Newspaper "Today's Edition" masthead, featured hero card with image, 2-3 column grid of article cards, "Curated Signals" section
- Community: Community avatar/header area, post feed with editorial cards, sidebar with community info
- Profile: Large avatar, "Curator of..." subtitle, Follow/Message buttons, tabbed content (Posts/Comments/Saved)
- Messages: Clean two-panel, conversation list left, thread right, chat bubbles
</context>

<tasks>

<task type="auto">
  <name>Task 1: Restyle home page as editorial newspaper front page</name>
  <files>services/frontend/app/page.tsx</files>
  <action>
Replace the minimal landing page with a rich editorial "front page" layout matching the mock. The page should feel like opening a magazine. Structure:

1. **Masthead section** — Keep "The Daily Discourse" in `.text-display` with `Separator` lines above/below. Add a date line below in `.text-label-caps text-muted-foreground` showing current date formatted as "Curated insights for the modern intellect. {weekday}, {month} {day}." Use a static tagline (the page is server-rendered).

2. **Featured section** (below masthead) — A 12-col grid (`lg:grid-cols-12`):
   - Left 8 cols: "Featured" hero card — a single large card (`bg-card border border-border rounded-[var(--radius)]`) with a placeholder gradient div for the hero image area (aspect-video, bg-muted), a headline in `.text-heading font-display font-bold`, a body snippet in `.text-body text-muted-foreground`, and a byline in `.text-label text-muted-foreground`. Link to `/r` with "Explore the feed" text.
   - Right 4 cols: "Trending" sidebar — a card with editorial rule header "TRENDING" in `.text-label-caps uppercase tracking-widest`, then 3-4 placeholder trending items (each with a number in `.text-heading font-display text-primary`, a title in `.text-body font-medium`, and a community slug in `.text-label text-muted-foreground`).

3. **Curated section** (below featured) — An `EditorialRule` component with label="Curated Signals", then a 3-column grid (`md:grid-cols-3 gap-[var(--space-lg)]`) with 3 placeholder cards. Each card: `bg-card border border-border rounded-[var(--radius)] p-[var(--space-md)]`, category label in `.text-label-caps text-primary uppercase`, headline in `.text-body font-display font-bold`, and excerpt in `.text-label text-muted-foreground`.

4. **Bottom CTA** — Below curated section, centered text: "Join the conversation" in `.text-headline font-display`, with two Buttons (primary "Explore Communities" linking to /r, outline "Sign In" linking to /login).

Use max-width `var(--page-max-width)`, horizontal padding `var(--space-md) lg:var(--space-xl)`, vertical padding `var(--space-2xl)`.

Import `EditorialRule` from `@/components/ui/editorial-rule` and `Separator` from `@/components/ui/separator`.

Note: This is a static placeholder front page — no API calls needed. The community/post feed pages handle real content. This page sells the editorial brand.
  </action>
  <verify>
    <automated>cd /Users/I570118/Downloads/Reddit\ Clone/services/frontend && npx next build 2>&1 | tail -20</automated>
  </verify>
  <done>Home page renders a magazine-style front page with masthead, featured hero, trending sidebar, curated section, and CTA — all using Soft Precision design tokens consistently.</done>
</task>

<task type="auto">
  <name>Task 2: Restyle content pages (communities list, community, profile, search) for editorial consistency</name>
  <files>
    services/frontend/app/r/page.tsx
    services/frontend/app/r/[community]/page.tsx
    services/frontend/app/u/[username]/page.tsx
    services/frontend/app/search/page.tsx
    services/frontend/components/profile/profile-header.tsx
  </files>
  <action>
Apply consistent editorial styling across content pages. Changes are styling-only (class names, layout structure) — do NOT change data fetching logic or component APIs.

**Communities list (`/r/page.tsx`):**
- Wrap in `py-[var(--space-2xl)]` for generous vertical spacing.
- Add an `EditorialRule` above the heading.
- Change heading to use `.text-display font-display` (was `.text-heading`) for a bolder masthead feel. 
- Change the grid cards: add `p-[var(--space-lg)]` (was `p-5`), use `rounded-[var(--radius)]` (was `rounded-sm`), add subtle hover: `hover:border-primary transition-colors` (was `hover:border-accent`). 
- Add an `EditorialRule` below the heading with `label="All Communities"`.
- Import `EditorialRule` from `@/components/ui/editorial-rule`.

**Community page (`/r/[community]/page.tsx`):**
- The page structure is already good (12-col grid). Add a thin `Separator` below the community header `<header>` block (after description, before SortBar).
- Change the community name `h1` from `.text-display` to keep it but add a bottom margin of `mb-2`.
- Add `EditorialRule` with label="Feed" before the `<SortBar>` component.
- Import `EditorialRule` from `@/components/ui/editorial-rule`.

**User profile (`/u/[username]/page.tsx`):**
- The structure is already good. Enhance the ProfileHeader:
  - In `profile-header.tsx`: Increase avatar from `h-16 w-16` to `h-20 w-20`. Add a subtitle area below username: if displayName exists, show it in `.text-body text-muted-foreground italic` (like "Curator of Structure & Space" in the mock). Change the EditorialRule at the bottom to have no label (already correct).
- In the page itself: The sidebar Card title — change from `.text-heading` to `.text-headline` for consistency. This is already correct actually.
- No structural changes needed — the 12-col grid layout matches the mock pattern.

**Search page (`/search/page.tsx`):**
- Add `EditorialRule` with label="Search" above the heading section.
- The rest is already well-styled. Import `EditorialRule` from `@/components/ui/editorial-rule`.

All changes should use existing design token classes. Do NOT introduce new CSS classes or modify globals.css.
  </action>
  <verify>
    <automated>cd /Users/I570118/Downloads/Reddit\ Clone/services/frontend && npx next build 2>&1 | tail -20</automated>
  </verify>
  <done>Communities list has editorial rule headers and refined card styling. Community page has separator and editorial rule before feed. Profile has larger avatar and subtitle support. Search has editorial rule header. All pages use consistent token classes.</done>
</task>

<task type="auto">
  <name>Task 3: Restyle inbox and submit pages for editorial consistency</name>
  <files>
    services/frontend/app/inbox/page.tsx
    services/frontend/app/r/[community]/submit/page.tsx
  </files>
  <action>
Apply editorial consistency to the remaining two content pages.

**Inbox page (`/inbox/page.tsx`):**
- Add `EditorialRule` with label="Inbox" above the `<h1>` tag. Import from `@/components/ui/editorial-rule`.
- Change the heading from `text-heading` to `text-headline` (they are the same class currently, so this is a no-op for clarity — but ensure it uses `text-headline font-display font-bold`).
- For the conversation list panel, add `bg-card rounded-[var(--radius)]` wrapper around the conversation buttons div for a card feel.
- For the empty inbox state, make the Mail icon use `text-primary` instead of `text-muted-foreground` for the editorial accent pop.
- For conversation header (`Conversation with u/...`), use `.text-headline font-display` instead of `.text-label font-bold` for editorial weight.

**Submit page (`/r/[community]/submit/page.tsx`):**
- Add `EditorialRule` with label="New Post" above the `<h1>` tag. Import from `@/components/ui/editorial-rule`.
- The page already uses proper editorial styling (heading with font-display, breadcrumb, motion card, tabs). Just ensure the `<h1>` uses `.text-headline font-display font-bold` (currently uses `.text-heading` which is the same, so verify it matches).
- No other changes needed — submit page already follows the editorial pattern well.

Keep all functional logic unchanged. Only modify class names and add EditorialRule elements.
  </action>
  <verify>
    <automated>cd /Users/I570118/Downloads/Reddit\ Clone/services/frontend && npx next build 2>&1 | tail -20</automated>
  </verify>
  <done>Inbox page has editorial rule header, conversation header uses display typography, empty state uses primary accent color. Submit page has editorial rule header. All pages now share consistent editorial treatment.</done>
</task>

</tasks>

<verification>
All pages compile without errors via `npx next build`. Every page uses:
- Serif display font (Playfair Display) for headings
- Sans font (Hanken Grotesk) for body/labels
- Off-white background (`bg-background`)
- Card surfaces (`bg-card border border-border rounded-[var(--radius)]`)
- Editorial rules as section dividers
- Consistent spacing via CSS custom properties
- Primary blue (`text-primary`) only for accent elements (links, active states, CTAs)
</verification>

<success_criteria>
- Home page looks like an editorial newspaper front page (masthead, featured, curated sections)
- All content pages use EditorialRule section dividers consistently
- Typography hierarchy is consistent: display for page mastheads, headline for section headings, body for content, label-caps for metadata
- No page uses raw unstyled elements or breaks the Soft Precision color palette
- `npx next build` succeeds without errors
</success_criteria>
