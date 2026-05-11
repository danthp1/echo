# Phase 10: Design System + Auth Pages - Pattern Map

**Mapped:** 2026-05-11
**Files analyzed:** 9 (5 modify, 4 create)
**Analogs found:** 9 / 9

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `services/frontend/app/globals.css` | config | transform | `services/frontend/app/globals.css` (self — in-place swap) | exact |
| `services/frontend/app/layout.tsx` | config | request-response | `services/frontend/app/layout.tsx` (self — modify) | exact |
| `services/frontend/app/(auth)/layout.tsx` | component | request-response | `services/frontend/components/providers.tsx` (wrapper shell) | role-match |
| `services/frontend/app/(auth)/login/page.tsx` | component | request-response | `services/frontend/app/(auth)/login/page.tsx` (self — markup rebuild) | exact |
| `services/frontend/app/(auth)/register/page.tsx` | component | request-response | `services/frontend/app/(auth)/register/page.tsx` (self — markup rebuild) | exact |
| `services/frontend/components/layout/sidebar.tsx` | component | event-driven | `services/frontend/components/layout/navbar.tsx` | role-match |
| `services/frontend/components/layout/bottom-nav.tsx` | component | event-driven | `services/frontend/components/layout/navbar.tsx` | role-match |
| `services/frontend/components/ui/logo.tsx` | component | transform | `services/frontend/components/layout/dark-mode-toggle.tsx` (client component shell) | partial |
| `services/frontend/public/logoecho.svg` | config | — | `UI mocks/logoecho.svg` (source asset — copy) | exact |

---

## Pattern Assignments

### `services/frontend/app/globals.css` (config, transform)

**Analog:** Self — in-place replacement of `:root {}` and `.dark {}` blocks.

**Current file structure** (lines 1–4 — preserve the import/variant lines verbatim):
```css
@import "tailwindcss";
@plugin "@tailwindcss/typography";

@custom-variant dark (&:is(.dark *));
```

**Current `:root {}` block** (lines 7–58 — REPLACE ENTIRELY):
```css
/* Current: oklch values, --radius: 0.125rem, --font-inter reference */
:root {
  --background: oklch(0.98 0.012 85);
  /* ... 30+ oklch tokens ... */
  --radius: 0.125rem;
  --sidebar-width: 296px;
}
```

**Current `.dark {}` block** (lines 61–81 — REPLACE ENTIRELY):
```css
.dark {
  --background: oklch(0.13 0.012 30);
  /* ... all oklch dark tokens ... */
}
```

**Current `@theme inline {}` block** (lines 84–116 — REPLACE ENTIRELY):
```css
@theme inline {
  /* Current problematic calc() radius pattern to replace: */
  --radius-sm: calc(var(--radius) - 2px);  /* produces 0px with old 0.125rem base */
  --radius-md: calc(var(--radius));
  --radius-lg: calc(var(--radius) + 2px);  /* produces 4px with old 0.125rem base */
  --font-sans: var(--font-inter), 'system-ui', sans-serif;  /* must update to --font-hanken */
}
```

**New `:root {}` target** (from RESEARCH.md code example, lines 531–571):
```css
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

  --page-max-width: 1280px;
  --content-width: 752px;
  --sidebar-width: 240px;
  --bottom-nav-height: 56px;
  --comment-indent: 20px;

  --space-xs: 4px;
  --space-sm: 8px;
  --space-md: 16px;
  --space-lg: 24px;
  --space-xl: 32px;
  --space-2xl: 48px;
  --space-3xl: 64px;
}
```

**New `.dark {}` target** (from RESEARCH.md code example, lines 574–594):
```css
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
```

**New `@theme inline {}` target** (from RESEARCH.md, lines 596–625 — critical: use explicit rem values NOT calc()):
```css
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

  --font-display: var(--font-playfair), 'Georgia', serif;
  --font-sans: var(--font-hanken), 'system-ui', sans-serif;  /* CHANGED from --font-inter */

  /* Explicit values — NOT calc() — to prevent radius drift */
  --radius-sm: 0.25rem;   /* 4px — chips, badges, tags */
  --radius-md: 1rem;      /* 16px — default containers */
  --radius-lg: 1.5rem;    /* 24px — large modals */
}
```

**Typography utility classes — rename + update sizes** (lines 119–145 in current file):
```css
/* Keep .text-display and .text-body (same names).
   Rename .text-heading → .text-headline (add alias for backward compat).
   Rename .text-label → .text-label-caps (add alias for backward compat).
   Update sizes per UI-SPEC 4-entry scale. */
.text-display {
  font-family: var(--font-display);
  font-size: 64px;          /* was 3rem/48px */
  font-weight: 700;
  line-height: 1.1;
  letter-spacing: -0.02em;
}

.text-headline {
  font-family: var(--font-display);
  font-size: 32px;          /* was 1.25rem/20px */
  font-weight: 700;
  line-height: 1.3;
}
.text-heading { /* backward-compat alias */ font-family: var(--font-display); font-size: 32px; font-weight: 700; line-height: 1.3; }

.text-body {
  font-family: var(--font-sans);
  font-size: 16px;
  font-weight: 400;
  line-height: 1.5;
}

.text-label-caps {
  font-family: var(--font-sans);
  font-size: 12px;          /* was 0.8125rem/13px */
  font-weight: 400;
  line-height: 1.0;
  letter-spacing: 0.1em;
}
.text-label { /* backward-compat alias */ font-family: var(--font-sans); font-size: 12px; font-weight: 400; line-height: 1.0; letter-spacing: 0.1em; }
```

---

### `services/frontend/app/layout.tsx` (config, request-response)

**Analog:** Self — targeted modifications to font imports, metadata, and layout structure.

**Current imports + font declarations** (lines 1–19 — MODIFY):
```tsx
// CURRENT (lines 1-19):
import type { Metadata } from 'next'
import { Playfair_Display, Inter } from 'next/font/google'
import './globals.css'
import { Providers } from '@/components/providers'
import { NavBar } from '@/components/layout/navbar'

const playfairDisplay = Playfair_Display({
  subsets: ['latin'],
  variable: '--font-playfair',
  display: 'swap',
  weight: ['400', '500', '600', '700', '900'],  // trim to ['400', '700']
  style: ['normal', 'italic'],
})

const inter = Inter({              // DELETE this block
  subsets: ['latin'],
  variable: '--font-inter',
  display: 'swap',
})
```

**Target imports + font declarations** (pattern from RESEARCH.md Pattern 2):
```tsx
// TARGET:
import type { Metadata } from 'next'
import { Playfair_Display, Hanken_Grotesk } from 'next/font/google'
import './globals.css'
import { Providers } from '@/components/providers'
import { Sidebar } from '@/components/layout/sidebar'
import { BottomNav } from '@/components/layout/bottom-nav'

const playfairDisplay = Playfair_Display({
  subsets: ['latin'],
  variable: '--font-playfair',
  display: 'swap',
  weight: ['400', '700'],           // trimmed from 5 weights to 2
  style: ['normal', 'italic'],
})

const hankenGrotesk = Hanken_Grotesk({
  subsets: ['latin'],
  variable: '--font-hanken',
  display: 'swap',
  weight: ['400'],
})
```

**Current metadata** (lines 21–24 — MODIFY):
```tsx
// CURRENT:
export const metadata: Metadata = {
  title: 'Reddit Clone',
  description: 'Midcentury Editorial Reddit Clone',
}
```

**Target metadata** (rebrand to Editorial Echo per D-14):
```tsx
// TARGET:
export const metadata: Metadata = {
  title: 'Editorial Echo',
  description: 'Soft Precision News',
}
```

**Current RootLayout body** (lines 26–44 — MODIFY):
```tsx
// CURRENT (lines 26-44):
export default function RootLayout({ children }) {
  return (
    <html lang="en" className={`${playfairDisplay.variable} ${inter.variable}`}>
      <body className="bg-background text-foreground font-sans antialiased">
        <Providers>
          <NavBar />
          {children}
        </Providers>
      </body>
    </html>
  )
}
```

**Target RootLayout body** (pattern from RESEARCH.md code example, lines 724–744):
```tsx
// TARGET:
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

---

### `services/frontend/app/(auth)/layout.tsx` (component, request-response) — CREATE

**Analog:** `services/frontend/components/providers.tsx` (thin Server Component wrapper shell pattern)

**Providers.tsx shell pattern** (lines 1, 27–32 — closest analog for a no-logic wrapper):
```tsx
// providers.tsx — the thin-wrapper pattern to copy:
export function Providers({ children }: { children: React.ReactNode }) {
  // ...
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
}
```

**Target auth layout** (Server Component — NO `'use client'`):
```tsx
// services/frontend/app/(auth)/layout.tsx
// Server Component (no 'use client' — D-09 / RESEARCH.md anti-pattern note)
// Purpose: visually isolates auth pages from the sidebar rendered in root layout.
// Uses position:fixed inset-0 z-50 to cover sidebar (z-40) on all auth routes.

export default function AuthLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <div className="fixed inset-0 z-50 bg-background flex items-center justify-center">
      {children}
    </div>
  )
}
```

**Critical:** No `'use client'` directive. This is a Server Component. The `fixed inset-0 z-50` pattern covers the sidebar (which is rendered at z-40 in root layout) so auth pages appear sidebar-free without restructuring the root layout.

---

### `services/frontend/app/(auth)/login/page.tsx` (component, request-response) — MODIFY MARKUP ONLY

**Analog:** Self — preserve all logic, replace outer JSX structure.

**Logic to preserve verbatim** (lines 1–129 in current file):
```tsx
// KEEP ALL OF THIS — do not touch:
'use client'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useState, Suspense } from 'react'
import { useRouter, useSearchParams } from 'next/navigation'

const loginSchema = z.object({
  email: z.string().email('Please enter a valid email address.'),
  password: z.string().min(6, 'Password must be at least 6 characters.'),
})

// LoginForm inner component (lines 26-129) — preserve entirely:
// - router, searchParams, serverError, isPending state
// - useForm with zodResolver(loginSchema)
// - onSubmit with BFF fetch('/api/auth/login'), redirect-safe from param (lines 58-65)
// - field registrations, error display, aria-invalid, aria-busy
// - Suspense wrapper requirement for useSearchParams
```

**Current outer JSX to REPLACE** (lines 131–171):
```tsx
// CURRENT outer shell (lines 131-171):
export default function LoginPage() {
  return (
    <div className="min-h-screen bg-background flex flex-col items-center justify-center px-4">
      {/* Masthead */}
      <div className="text-center mb-8">
        <h1 className="text-display font-display text-foreground tracking-tight">
          The Daily Discourse    {/* REBRAND */}
        </h1>
        <Separator className="my-4 max-w-[200px] mx-auto" />
        <p className="text-label text-muted-foreground uppercase tracking-widest">
          Member Sign In
        </p>
      </div>
      {/* Login card */}
      <motion.div
        initial={{ opacity: 0, scale: 0.95 }}
        animate={{ opacity: 1, scale: 1 }}
        transition={springs.modal}     {/* KEEP springs.modal */}
        className="w-full max-w-[400px] bg-card border border-border rounded-[var(--radius-lg)] p-8 shadow-sm"
      >
        <Suspense fallback={<div className="h-48" />}>
          <LoginForm />
        </Suspense>
        {/* ... footer link ... */}
      </motion.div>
    </div>
  )
}
```

**Target outer JSX** (from RESEARCH.md code example lines 678–715 + mock code.html):
```tsx
// ADD to imports: Logo from '@/components/ui/logo'
// Card structure per login_editorial_echo/code.html + RESEARCH.md UI-SPEC contract:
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

**Mock reference card structure** (from `UI mocks/login_editorial_echo/code.html` lines 114–165):
- Outer card: `bg-surface-container-lowest rounded-brand border border-outline-variant p-8 shadow-[0px_10px_30px_rgba(0,51,255,0.04)]` → translate to shadcn tokens: `bg-card border border-border rounded-[var(--radius)] p-8 md:p-12 shadow-[0px_10px_30px_rgba(0,51,255,0.04)]`
- Logo placeholder in mock: `w-16 h-16 bg-primary-container rounded-brand` → replace with `<Logo className="h-12 w-auto mx-auto mb-4 text-primary" />`
- Heading: `font-headline-md text-headline-md text-primary` → `text-headline font-display text-primary`
- Subheading: `font-body-md text-body-md text-on-surface-variant` → `text-label-caps text-muted-foreground`
- Fields: keep existing react-hook-form `register('email')` / `register('password')` — no Material Symbols icons (deferred)
- CTA button: keep shadcn `<Button type="submit" className="w-full">` (already renders Electric Blue via `--primary` token swap)
- Footer: `border-t border-outline-variant pt-6` footer → translate to `<Separator className="my-6" />`

---

### `services/frontend/app/(auth)/register/page.tsx` (component, request-response) — MODIFY MARKUP ONLY

**Analog:** Self — preserve all logic (lines 1–71), replace outer JSX structure (lines 73–179).

**Logic to preserve verbatim** (lines 1–71):
```tsx
// KEEP ALL OF THIS:
'use client'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useState } from 'react'
import { useRouter } from 'next/navigation'

const registerSchema = z.object({
  username: z.string().min(3).max(20).regex(/^[a-zA-Z0-9_]+$/),
  email: z.string().email(),
  password: z.string().min(6),
})

// RegisterPage: router, serverError, isPending, useForm with zodResolver
// onSubmit: BFF fetch('/api/auth/register'), router.push('/'), router.refresh()
// All field registrations (username, email, password), aria-invalid, aria-busy
```

**Current outer JSX to REPLACE** (lines 73–179 — outer masthead + card structure):
```tsx
// CURRENT (shows what changes):
// - Title: "The Daily Discourse" → "Editorial Echo"
// - Subtitle: "Create Your Account" → "Join the Echo"
// - Card: rounded-[var(--radius-lg)] → rounded-[var(--radius)]
// - shadow-sm → shadow-[0px_10px_30px_rgba(0,51,255,0.04)]
// - No Logo component currently
// - Link style: hover:text-accent → hover:text-primary/80
```

**Target outer JSX** (from `UI mocks/register_editorial_echo/code.html` lines 111–163, adapted):
```tsx
// ADD Logo import.
// Note: register mock has first/last name split — per D-12 these are DEFERRED.
// Only render: username + email + password fields (existing form logic, existing field names).
export default function RegisterPage() {
  // ... existing state + form logic ...
  return (
    <div className="min-h-screen bg-background flex flex-col items-center justify-center px-4">
      {/* Brand anchor — above card per register mock (code.html line 112) */}
      <div className="text-center mb-10">
        <Logo className="h-12 w-auto mx-auto mb-4 text-primary" />
        <p className="text-label-caps text-muted-foreground uppercase tracking-widest">
          Soft Precision News
        </p>
      </div>

      <motion.div
        initial={{ opacity: 0, scale: 0.95 }}
        animate={{ opacity: 1, scale: 1 }}
        transition={springs.modal}
        className="w-full max-w-[480px] bg-card border border-border rounded-[var(--radius)]
                   p-8 md:p-12 shadow-[0px_10px_30px_rgba(0,51,255,0.04)]"
      >
        <header className="mb-8 text-center">
          <h1 className="text-headline font-display text-foreground mb-2">Join the Echo</h1>
          <p className="text-body text-muted-foreground">
            Create an account to start curating your news.
          </p>
        </header>

        <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-6">
          {/* Username — replaces first/last name split from mock */}
          {/* Email, Password fields — same as current */}
          {/* Submit button */}
        </form>

        <Separator className="my-8" />

        <p className="text-label-caps text-center text-muted-foreground">
          Already have an account?{' '}
          <Link href="/login" className="text-primary hover:underline font-medium">
            Sign in
          </Link>
        </p>
      </motion.div>
    </div>
  )
}
```

**Mock structural delta** (register mock `code.html` lines 114–163):
- Card: `bg-surface-container-lowest border border-outline-variant rounded-[16px] p-8 md:p-12 shadow-[0_10px_30px_rgba(0,51,255,0.04)]` → `bg-card border border-border rounded-[var(--radius)] p-8 md:p-12 shadow-[0px_10px_30px_rgba(0,51,255,0.04)]`
- Heading: `font-headline-md text-headline-md text-on-surface` → `text-headline font-display text-foreground`
- Subheading: `font-body-md text-body-md text-secondary` → `text-body text-muted-foreground`
- First/last name grid (`grid-cols-1 md:grid-cols-2`) → replace with single `username` field
- Fields: `border border-outline-variant rounded-lg px-4 py-3 focus:border-primary-container focus:ring-1 focus:ring-primary-container` → use shadcn `<Input>` (CSS var tokens handle border/ring automatically)
- CTA button in mock: `bg-primary-container text-on-primary` → shadcn `<Button type="submit" className="w-full">` (default variant already uses `--primary`/`--primary-foreground`)

---

### `services/frontend/components/layout/sidebar.tsx` (component, event-driven) — CREATE

**Analog:** `services/frontend/components/layout/navbar.tsx`

**Navbar client component pattern** (lines 1–13 — copy the client + imports structure):
```tsx
'use client'

import Link from 'next/link'
import { useState } from 'react'
import { Mail } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { DarkModeToggle } from '@/components/layout/dark-mode-toggle'
import { apiFetch } from '@/lib/api'
import { useRouter } from 'next/navigation'
```

**Navbar useQuery auth pattern** (lines 24–29 — adapt for getCurrentUser):
```tsx
// ADAPT: change from DM count to current user query
const { data: dmData } = useQuery<UnreadDMResponse>({
  queryKey: ['messages', 'unread-count'],
  queryFn: () => apiFetch<UnreadDMResponse>('/messages/unread-count'),
  refetchInterval: 30000,
  retry: false,
})
```

**Target sidebar pattern** (from RESEARCH.md Pattern 5, lines 352–386):
```tsx
'use client'

import { usePathname } from 'next/navigation'
import Link from 'next/link'
import { Home, TrendingUp, Globe, PenLine, Settings, HelpCircle } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { Logo } from '@/components/ui/logo'
import { Separator } from '@/components/ui/separator'
import { DarkModeToggle } from '@/components/layout/dark-mode-toggle'
import { Button } from '@/components/ui/button'
import { getCurrentUser, logout } from '@/lib/auth'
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

interface SidebarProps {
  className?: string
}

export function Sidebar({ className }: SidebarProps) {
  // Auth state — from lib/auth.ts getCurrentUser()
  const { data: user } = useQuery({
    queryKey: ['auth', 'me'],
    queryFn: () => getCurrentUser(),
    retry: false,
  })

  return (
    <aside
      className={cn(
        'fixed left-0 top-0 h-full w-[var(--sidebar-width)] z-40',
        'flex flex-col border-r border-border bg-card',
        className
      )}
    >
      {/* Logo header */}
      <div className="p-4 border-b border-border">
        <Link href="/" className="flex items-center gap-3">
          <Logo className="h-8 w-auto text-primary" />
          <span className="font-display font-bold text-foreground">Editorial Echo</span>
        </Link>
      </div>

      {/* Primary nav */}
      <nav className="flex-1 p-3 space-y-1">
        {NAV_LINKS.map(link => <NavLink key={link.href} {...link} />)}
        <Separator className="my-2" />
        <NavLink href="/submit" label="Create Post" icon={PenLine} />
        <Separator className="my-2" />
        <NavLink href="/settings" label="Settings" icon={Settings} />
        <NavLink href="/help" label="Help" icon={HelpCircle} />
      </nav>

      {/* Bottom: dark mode toggle + auth block */}
      <div className="p-3 border-t border-border space-y-2">
        <DarkModeToggle />
        {user ? (
          <div className="flex items-center gap-3 px-4 py-2">
            {/* Avatar + username + logout */}
            <span className="text-sm text-foreground flex-1 truncate">{user.username}</span>
            <Button variant="ghost" size="sm" onClick={() => logout()}>
              Sign Out
            </Button>
          </div>
        ) : (
          <div className="flex flex-col gap-1">
            <Button asChild variant="default" size="sm" className="w-full">
              <Link href="/login">Sign In</Link>
            </Button>
            <Button asChild variant="outline" size="sm" className="w-full">
              <Link href="/register">Register</Link>
            </Button>
          </div>
        )}
      </div>
    </aside>
  )
}
```

**DarkModeToggle hydration pattern** (from `dark-mode-toggle.tsx` lines 8–51 — reuse, do not re-implement):
```tsx
// The DarkModeToggle already handles:
// - useEffect + setMounted(true) to avoid hydration mismatch (line 10-29)
// - localStorage 'theme' read + system preference fallback
// - document.documentElement.classList.add/remove('dark')
// Import and use directly in sidebar — do not inline this logic.
const [mounted, setMounted] = useState(false)
useEffect(() => { setMounted(true); /* read localStorage */ }, [])
if (!mounted) { return <Button disabled>...</Button> }
```

---

### `services/frontend/components/layout/bottom-nav.tsx` (component, event-driven) — CREATE

**Analog:** `services/frontend/components/layout/navbar.tsx` (client component with Link/icon pattern)

**Navbar Link + icon pattern** (lines 48–53 — the icon-link building block):
```tsx
// Navbar's icon link pattern to adapt for bottom nav:
<Link
  href="/inbox#messages"
  aria-label="Direct messages"
  className="relative inline-flex items-center justify-center min-h-[44px] min-w-[44px]
             text-muted-foreground hover:text-foreground transition-colors
             rounded-[var(--radius)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
>
  <Mail className="h-5 w-5" aria-hidden="true" />
</Link>
```

**Target bottom nav pattern:**
```tsx
'use client'

import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { Home, TrendingUp, Globe, PenLine, Settings } from 'lucide-react'
import { cn } from '@/lib/utils'

const BOTTOM_NAV_LINKS = [
  { href: '/', label: 'Home', icon: Home },
  { href: '/popular', label: 'Popular', icon: TrendingUp },
  { href: '/all', label: 'All', icon: Globe },
  { href: '/submit', label: 'Create', icon: PenLine },
  { href: '/settings', label: 'Settings', icon: Settings },
]

interface BottomNavProps {
  className?: string
}

export function BottomNav({ className }: BottomNavProps) {
  const pathname = usePathname()

  return (
    <nav
      className={cn(
        'fixed bottom-0 left-0 right-0 z-40',
        'h-[var(--bottom-nav-height)] bg-card border-t border-border',
        'flex items-center justify-around px-2',
        className
      )}
    >
      {BOTTOM_NAV_LINKS.map(({ href, label, icon: Icon }) => {
        const isActive = pathname === href
        return (
          <Link
            key={href}
            href={href}
            aria-label={label}
            className={cn(
              'flex flex-col items-center justify-center gap-0.5 flex-1',
              'min-h-[44px] text-xs transition-colors',
              'rounded-[var(--radius-sm)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
              isActive ? 'text-primary' : 'text-muted-foreground hover:text-foreground'
            )}
          >
            <Icon className="h-5 w-5" aria-hidden="true" />
            <span className="sr-only">{label}</span>
          </Link>
        )
      })}
    </nav>
  )
}
```

**Layout offset applied in root layout** (from RESEARCH.md root layout code, line 736):
```tsx
// Root layout main wrapper provides padding-bottom on mobile to clear the bottom nav:
<main className="md:pl-[var(--sidebar-width)] pb-[var(--bottom-nav-height)] md:pb-0">
```

---

### `services/frontend/components/ui/logo.tsx` (component, transform) — CREATE

**Analog:** `services/frontend/components/layout/dark-mode-toggle.tsx` (presentational client component with SVG and `className` prop)

**DarkModeToggle className prop pattern** (lines 46–51 — the presentational component shell):
```tsx
// DarkModeToggle shows how to accept className and apply to Button wrapper:
return (
  <Button variant="ghost" size="icon" className="h-9 w-9" disabled>
    <Sun className="h-4 w-4" />
    <span className="sr-only">Toggle dark mode</span>
  </Button>
)
```

**SVG source** (from `UI mocks/logoecho.svg` — all 4 paths have `fill="#0057D2"`, one also `stroke="#0057D2"`):
```svg
<svg width="56" height="50" viewBox="0 0 56 50" fill="none" xmlns="http://www.w3.org/2000/svg">
  <!-- Path 1: complex wave shape -->
  <path d="M9.18174..." fill="#0057D2" stroke="#0057D2" stroke-linejoin="round"/>
  <!-- Path 2: lower arc -->
  <path d="M33.7307..." fill="#0057D2"/>
  <!-- Path 3: outline detail (long) -->
  <path d="M39.2306..." fill="#0057D2"/>
  <!-- Path 4: circle/eye mark -->
  <path d="M25.1855..." fill="#0057D2" stroke="#0057D2"/>
</svg>
```

**Target Logo component** (from RESEARCH.md Pattern 4 + SVG paths from asset):
```tsx
// services/frontend/components/ui/logo.tsx
// Pure presentational — no 'use client' needed (no hooks/effects)
// All fill="#0057D2" → fill="currentColor" for dark mode via CSS color property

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
      aria-hidden="true"
      className={className}
    >
      <path
        d="M9.18174 21.3177C9.18174 21.3177 4.18114 27.3242 4.18114 20.8166C4.18114 14.3089 12.1754 8.32443 18.6805 6.81658C25.1855 5.30873 24.7818 5.19735 28.6817 5.8177C31.3677 6.24494 32.971 6.73373 35.1817 8.3177C38.3957 10.6204 40.3279 12.88 40.6817 16.8177C41.0193 20.5735 39.2516 22.6655 37.1817 25.8177C34.6006 29.7484 29.6813 32.8178 28.1817 33.8177C26.6821 34.8176 31.4885 35.3921 35.6814 32.3178C39.8742 29.2434 43.3721 25.847 44.6855 20.8166C45.3383 18.3167 45.6855 14.3008 44.1817 11.3177C42.0056 7.00091 39.1821 4.31753 35.6817 2.3177C32.1814 0.317859 22.2044 -0.494029 14.6855 2.31332C7.1667 5.12068 1.1884 14.8189 0.685712 16.8177C0.183023 18.8165 0.653365 22.7829 2.68174 23.8177C4.42106 24.7051 6.14303 25.0198 7.68174 23.8177C8.57896 23.1168 9.18174 21.3177 9.18174 21.3177Z"
        fill="currentColor"
        stroke="currentColor"
        strokeLinejoin="round"
      />
      <path
        d="M33.7307 44.8008C41.7483 42.1303 45.4517 38.2836 50.2111 31.3008C53.0751 27.0988 54.2111 21.3008 54.7111 20.8008C52.2306 30.5977 48.7306 43.0977 39.2306 47.5977C21.5361 53.4227 4.33099 41.5977 3.73031 40.0977C3.12964 38.5977 8.72969 42.2183 11.7377 43.3006C17.3238 45.3109 25.5631 47.5212 33.7307 44.8008Z"
        fill="currentColor"
      />
      <path
        d="M39.2306 47.5977L39.387 48.0726L39.4166 48.0629L39.4447 48.0495L39.2306 47.5977Z..."
        fill="currentColor"
      />
      {/* NOTE: Path 3 is the long outline/detail path — copy full d="..." from logoecho.svg */}
      <path
        d="M25.1855 11.3008C29.0846 11.3008 32.1855 14.2429 32.1855 17.8008C32.1855 21.3587 29.0846 24.3008 25.1855 24.3008C21.2865 24.3008 18.1855 21.3587 18.1855 17.8008C18.1855 14.2429 21.2865 11.3008 25.1855 11.3008ZM25.6855 13.3008C23.2003 13.3008 21.1855 15.3155 21.1855 17.8008C21.1855 20.2861 23.2003 22.3008 25.6855 22.3008C28.1708 22.3008 30.1855 20.2861 30.1855 17.8008C30.1855 15.3155 28.1708 13.3008 25.6855 13.3008Z"
        fill="currentColor"
        stroke="currentColor"
      />
    </svg>
  )
}
```

**Implementation note:** The implementer MUST copy the full path `d` attribute for path 3 (the long outline detail path) directly from `/Users/I570118/Downloads/Reddit Clone/UI mocks/logoecho.svg` line 4 — it is too long to reproduce in full here. Replace all `fill="#0057D2"` and `stroke="#0057D2"` values with `currentColor`.

**Usage:** `<Logo className="h-12 w-auto text-primary" />` — the `text-primary` sets `color: var(--primary)`, `currentColor` in SVG paths inherits this value. In dark mode, `--primary` becomes `#bcc3ff` automatically.

---

## Shared Patterns

### Client Component Declaration
**Source:** `services/frontend/components/layout/navbar.tsx` line 1, `services/frontend/app/(auth)/login/page.tsx` line 1
**Apply to:** `sidebar.tsx`, `bottom-nav.tsx` — both require hooks
```tsx
'use client'
```

### Framer Motion Card Entry Animation
**Source:** `services/frontend/app/(auth)/login/page.tsx` lines 146–150
**Apply to:** `login/page.tsx` (keep), `register/page.tsx` (keep)
```tsx
import { motion } from 'framer-motion'
import { springs } from '@/lib/springs'

<motion.div
  initial={{ opacity: 0, scale: 0.95 }}
  animate={{ opacity: 1, scale: 1 }}
  transition={springs.modal}
  className="w-full max-w-md bg-card border border-border rounded-[var(--radius)] ..."
>
```

### React Query Auth State
**Source:** `services/frontend/components/layout/navbar.tsx` lines 24–29 (adapted from DM query)
**Referenced in RESEARCH.md Pattern 6, sourcing from `lib/auth.ts` lines 53–61**
**Apply to:** `sidebar.tsx` user auth block
```tsx
import { getCurrentUser } from '@/lib/auth'
import { useQuery } from '@tanstack/react-query'

const { data: user } = useQuery({
  queryKey: ['auth', 'me'],
  queryFn: () => getCurrentUser(),
  retry: false,
})
// user is User | null — null means guest
```

### cn Utility for Conditional Classes
**Source:** Used throughout — `services/frontend/components/ui/button.tsx` line 44
**Apply to:** `sidebar.tsx`, `bottom-nav.tsx` active state classes
```tsx
import { cn } from '@/lib/utils'

className={cn(
  'base-classes-always-applied',
  isActive ? 'active-classes' : 'inactive-classes'
)}
```

### usePathname Active Route Detection
**Source:** RESEARCH.md Pattern 5 (verified pattern, Next.js App Router built-in)
**Apply to:** `sidebar.tsx` NavLink, `bottom-nav.tsx` link rendering
```tsx
import { usePathname } from 'next/navigation'

const pathname = usePathname()
const isActive = pathname === href
```

### shadcn CSS Variable Token Usage
**Source:** `services/frontend/components/ui/button.tsx` lines 7–34, `services/frontend/components/ui/input.tsx` lines 9–17
**Apply to:** All JSX in auth pages, sidebar, bottom-nav — use shadcn tokens, not raw hex
```tsx
// button.tsx uses var tokens throughout:
'bg-primary text-primary-foreground hover:bg-primary/90'           // default
'border border-input bg-background hover:bg-accent/10 hover:text-accent'  // outline
'rounded-[var(--radius)]'                                          // radius

// input.tsx uses var tokens:
'rounded-[var(--radius)] border border-input bg-background'
'focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2'
// After token swap in globals.css, these automatically become Soft Precision values
```

### Form Field Pattern (react-hook-form + shadcn)
**Source:** `services/frontend/app/(auth)/login/page.tsx` lines 77–129, `register/page.tsx` lines 94–164
**Apply to:** Auth pages — preserve this pattern verbatim in form body
```tsx
<div className="space-y-1.5">
  <Label htmlFor="email" className="text-label uppercase tracking-wider">
    Email
  </Label>
  <Input
    id="email"
    type="email"
    autoComplete="email"
    placeholder="you@example.com"
    {...register('email')}
    aria-invalid={!!errors.email}
  />
  {errors.email && (
    <p className="text-label text-destructive">{errors.email.message}</p>
  )}
</div>
```

### Server Error Display
**Source:** `services/frontend/app/(auth)/login/page.tsx` lines 113–116
**Apply to:** Both auth pages — keep verbatim
```tsx
{serverError && (
  <p className="text-label text-destructive text-center" role="alert">
    {serverError}
  </p>
)}
```

### Submit Button with Loading State
**Source:** `services/frontend/app/(auth)/login/page.tsx` lines 119–127
**Apply to:** Both auth pages — keep verbatim
```tsx
<Button
  type="submit"
  className="w-full"
  disabled={isPending}
  aria-busy={isPending}
>
  {isPending ? 'Signing in…' : 'Sign In'}
</Button>
```

---

## Test Patterns

### Existing Test Structure
**Source:** `services/frontend/app/api/__tests__/proxy.test.ts`
**Apply to:** New test files for sidebar, login, register

**Test file structure to copy:**
```ts
// Location pattern: __tests__/ subdirectory adjacent to the component
// services/frontend/components/layout/__tests__/sidebar.test.tsx
// services/frontend/app/(auth)/login/__tests__/login.test.tsx
// services/frontend/app/(auth)/register/__tests__/register.test.tsx

import { describe, it, expect, vi, beforeEach } from 'vitest'

describe('ComponentName', () => {
  it('renders expected elements', () => {
    // ...
  })
})
```

**Test framework:** Vitest 4.1.5. Config at `services/frontend/vitest.config.ts`. Run: `cd services/frontend && npm test -- --run`.

---

## No Analog Found

No files in this phase lack analogs. All patterns are grounded in existing codebase code.

| File | Notes |
|---|---|
| `services/frontend/public/logoecho.svg` | Direct file copy from `UI mocks/logoecho.svg` — no transformation needed |

---

## Metadata

**Analog search scope:** `services/frontend/app/`, `services/frontend/components/`, `UI mocks/`
**Files scanned:** 14 source files read directly
**Pattern extraction date:** 2026-05-11
