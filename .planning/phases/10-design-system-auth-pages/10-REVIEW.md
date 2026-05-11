---
phase: 10-design-system-auth-pages
reviewed: 2026-05-11T12:00:00Z
depth: standard
files_reviewed: 13
files_reviewed_list:
  - services/frontend/components/ui/logo.tsx
  - services/frontend/public/logoecho.svg
  - services/frontend/components/layout/__tests__/sidebar.test.tsx
  - services/frontend/app/(auth)/login/__tests__/login.test.tsx
  - services/frontend/app/(auth)/register/__tests__/register.test.tsx
  - services/frontend/app/globals.css
  - services/frontend/components/layout/sidebar.tsx
  - services/frontend/components/layout/bottom-nav.tsx
  - services/frontend/app/layout.tsx
  - services/frontend/app/(auth)/layout.tsx
  - services/frontend/app/(auth)/login/page.tsx
  - services/frontend/app/(auth)/register/page.tsx
  - services/frontend/components/ui/button.tsx
findings:
  critical: 5
  warning: 6
  info: 5
  total: 16
status: issues_found
---

# Phase 10: Code Review Report

**Reviewed:** 2026-05-11T12:00:00Z
**Depth:** standard
**Files Reviewed:** 13
**Status:** issues_found

## Summary

This phase delivers the design system foundation (CSS tokens, typography, Tailwind v4 theme), the layout shell (root layout, sidebar, bottom nav), the auth page pair (login/register), the Logo component, the Button component, the static SVG asset, and test suites for sidebar and auth pages. The structural and visual work is largely sound. Five blockers must be resolved before shipping: an open redirect bypass in the login page, a logout that silently discards network errors leaving the session cookie alive, a password-strength mismatch that misleads users, a `Button` ghost variant using a background color as a text color rendering near-invisible text, and a `Sidebar` test suite that will crash at runtime due to a missing React Query provider. Six warnings cover a React Query cache invalidation gap, missing ARIA linkage between inputs and errors, a bottom-nav `sr-only` label hiding text from sighted users, duplicate CSS class definitions, a stacking-context gap in the auth layout, and a `logout()` unhandled-promise call site. Five info items cover minor quality and naming concerns.

---

## Critical Issues

### CR-01: Open Redirect — `decodeURIComponent` Applied Before Protocol Check

**File:** `services/frontend/app/(auth)/login/page.tsx:61-66`

**Issue:** The `from` parameter is validated with `startsWith('/')` and `!includes('://')` _before_ calling `decodeURIComponent`. An attacker can bypass this check by encoding the colon: `?from=%2F%2Fevil.com%2Fpath` passes `startsWith('/')` (the raw string begins with `%2F`) and does not contain `://` as a literal sequence. After `decodeURIComponent` it becomes `//evil.com/path`, which browsers treat as a protocol-relative URL. `router.push('//evil.com/path')` navigates off-site. The validation and decode order must be swapped — decode first, then validate.

**Fix:**
```ts
const rawFrom = searchParams.get('from')
// Decode FIRST, then validate — never validate the encoded form
const decoded = rawFrom ? decodeURIComponent(rawFrom) : null
const redirectTo =
  decoded &&
  decoded.startsWith('/') &&
  !decoded.startsWith('//') &&   // block protocol-relative URLs
  !decoded.includes('://')
    ? decoded
    : '/'
router.push(redirectTo)
```

---

### CR-02: Logout Swallows Errors — Session Cookie May Survive

**File:** `services/frontend/lib/auth-client.ts:33-35`

**Issue:** `logout()` fires a POST to `/api/auth/logout` but never checks `response.ok`. If the server returns a non-2xx response the function returns normally and the call site in `sidebar.tsx:90` receives no error signal. The UI shows the user as signed out while the HttpOnly session cookie remains valid on the server — the user's session is not actually terminated. A concurrent tab will continue to have an authenticated session. The call site compounds the problem: `onClick={() => logout()}` does not await the async function, so even a thrown error becomes an unhandled promise rejection.

**Fix:**
```ts
// lib/auth-client.ts
export async function logout(): Promise<void> {
  const response = await fetch('/api/auth/logout', { method: 'POST' })
  if (!response.ok) {
    throw new Error(`Logout failed: ${response.status}`)
  }
}

// sidebar.tsx — handle the promise and navigate on success
onClick={async () => {
  try {
    await logout()
    router.push('/login')
    router.refresh()
  } catch {
    // surface to user via toast or inline error
  }
}}
```

---

### CR-03: Password Hint Contradicts Schema — Users Submit Passwords Below Stated Minimum

**File:** `services/frontend/app/(auth)/register/page.tsx:147-149`

**Issue:** The hint text at line 148 reads "Must be at least 8 characters long." but the zod schema at line 27 enforces `min(6, ...)`. A user typing 6 or 7 characters sees no validation error (the schema accepts them) yet the hint claims their password is too short. Conversely, a user who carefully reads the hint and enters 8 characters may later shorten to 7 in an edit — the form submits fine while the displayed requirement says it should fail. The frontend lies to the user about the security requirement.

**Fix:**
```ts
// register/page.tsx — raise schema to match the UX promise
password: z.string().min(8, 'Password must be at least 8 characters.'),

// Remove the static hint paragraph (lines 147-149) entirely.
// The dynamic zod error message becomes the single source of truth.
```

---

### CR-04: Button `ghost` Variant Uses Background Color Token as Text Color

**File:** `services/frontend/components/ui/button.tsx:19`

**Issue:** The `ghost` variant is defined as `'hover:bg-accent/10 hover:text-accent'`. The `--accent` token is `#dfe0ff` (light lavender — a near-white background fill). Using it as a foreground text color renders nearly invisible text on the light-mode background (`--background: #fbf9f8`). The correct token for text on an accent-colored surface is `accent-foreground` (`--accent-foreground: #000d60`, a dark navy). Any ghost button in the current UI (including the "Sign Out" button in the sidebar) will show unreadable hover text.

**Fix:**
```ts
ghost: 'hover:bg-accent/10 hover:text-accent-foreground',
```

---

### CR-05: Sidebar Test Suite Crashes — Missing React Query Provider

**File:** `services/frontend/components/layout/__tests__/sidebar.test.tsx:6-9`

**Issue:** `<Sidebar />` is a `'use client'` component that calls `useQuery` from `@tanstack/react-query` at line 47 of `sidebar.tsx`. Rendering `<Sidebar />` without a wrapping `QueryClientProvider` throws: "No QueryClient set, use QueryClientProvider to set one." All three tests in this file will fail at runtime with this error rather than exercising any assertions. The tests as written give false confidence — they appear to cover navigation rendering but will never reach the assertions.

**Fix:**
```tsx
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'

function renderWithQueryClient(ui: React.ReactElement) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>
  )
}

describe('Sidebar', () => {
  it('renders Home nav link', () => {
    renderWithQueryClient(<Sidebar />)
    expect(screen.getByRole('link', { name: /home/i })).toBeInTheDocument()
  })
  // ... repeat for other tests
})
```

---

## Warnings

### WR-01: React Query Auth Cache Not Invalidated on Logout — Stale User Persists in UI

**File:** `services/frontend/components/layout/sidebar.tsx:47-51`

**Issue:** The auth query uses the global stale time (likely 60 seconds per a typical providers config). After a successful logout, nothing invalidates the `['auth', 'me']` query cache. The sidebar will continue to show the old username and "Sign Out" button for up to 60 seconds. The `queryFn` also wraps `getCurrentUser` in an unnecessary arrow function — `getCurrentUser` is already `async` and can be passed directly.

**Fix:**
```ts
// sidebar.tsx — pass queryFn directly and set staleTime
const queryClient = useQueryClient()

const { data: user } = useQuery({
  queryKey: ['auth', 'me'],
  queryFn: getCurrentUser,
  retry: false,
  staleTime: 0,
})

// In the logout handler:
await logout()
queryClient.setQueryData(['auth', 'me'], null)
router.push('/login')
router.refresh()
```

---

### WR-02: Bottom Nav Label Text Is `sr-only` — Sighted Users See No Text Labels

**File:** `services/frontend/components/layout/bottom-nav.tsx:47`

**Issue:** Each nav item wraps its label in `<span className="sr-only">`, making text invisible to sighted users. The `aria-label` on the `<Link>` at line 38 already provides the label to assistive technology — the `sr-only` span is both redundant (duplicates the aria-label) and harmful (hides the label from sighted users). The sidebar shows icon plus visible text; the bottom nav shows only icons, creating an inconsistent navigation pattern.

**Fix:**
```tsx
// Remove sr-only; render visible label text
<Icon className="h-5 w-5" aria-hidden="true" />
<span className="text-xs">{label}</span>

// Remove the now-redundant aria-label from the Link
<Link key={href} href={href} className={...}>
```

---

### WR-03: `aria-invalid` Not Paired With `aria-describedby` — Screen Readers Cannot Locate Error Text

**File:** `services/frontend/app/(auth)/login/page.tsx:88, 105` and `services/frontend/app/(auth)/register/page.tsx:109, 127, 144`

**Issue:** Inputs set `aria-invalid={!!errors.field}` when validation fails, correctly signaling an invalid state. However, the error `<p>` elements have no `id` and the inputs have no `aria-describedby`. A screen reader announces "this field is invalid" but has no programmatic path to find the error message text. The user must navigate manually to locate what is wrong.

**Fix:**
```tsx
<Input
  id="email"
  type="email"
  {...register('email')}
  aria-invalid={!!errors.email}
  aria-describedby={errors.email ? 'email-error' : undefined}
/>
{errors.email && (
  <p id="email-error" className="text-label text-destructive" role="alert">
    {errors.email.message}
  </p>
)}
```

---

### WR-04: Duplicate CSS Class Definitions — `text-headline` and `text-heading` Are Identical

**File:** `services/frontend/app/globals.css:109-121`

**Issue:** `.text-headline` (lines 109-114) and `.text-heading` (lines 115-120) are defined with identical property sets: `font-family: var(--font-display)`, `font-size: 32px`, `font-weight: 700`, `line-height: 1.3`. Two divergent names that map to identical styles create maintenance confusion — future changes to one will silently leave the other stale, causing visual drift across components using different class names.

**Fix:** Remove one definition. If both semantic names are needed (page-level heading vs editorial headline), give them distinct values. Otherwise eliminate `.text-heading` and update usages to `.text-headline`.

---

### WR-05: Auth Layout `z-50` Does Not Reliably Cover Sidebar on Initial Render

**File:** `services/frontend/app/(auth)/layout.tsx:7`

**Issue:** The auth layout wrapper uses `fixed inset-0 z-50 bg-background`. The root layout unconditionally renders `<Sidebar className="hidden md:flex" />` — visible on desktop (`md:` breakpoint removes `hidden`). The sidebar uses `z-40`. On desktop, the `z-50` auth overlay should correctly cover the `z-40` sidebar. However, if any component in the app (dialogs, toasts, dropdowns) uses a z-index above 50 (common in UI libraries), those components will render above the auth overlay. A more defensive value is `z-[100]`.

More critically: the root layout renders `<Sidebar>` and `<BottomNav>` for all routes including auth routes. These components fire their own data fetches (React Query auth call) before the `z-50` overlay paints. On slow connections the sidebar briefly appears before the overlay.

**Fix:**
```tsx
// app/(auth)/layout.tsx
<div className="fixed inset-0 z-[100] bg-background overflow-y-auto">
  {children}
</div>
```

For the sidebar flash: ensure `<Sidebar>` is suppressed on auth routes (or move auth routes outside the root layout that renders the shell).

---

### WR-06: Static SVG Asset Has Hardcoded Color — Diverges from Design Token

**File:** `services/frontend/public/logoecho.svg:2-5`

**Issue:** Every path in `logoecho.svg` uses hardcoded `fill="#0057D2"`. The design token `--primary` is `#0024c1` (a darker blue). The TSX `Logo` component correctly uses `fill="currentColor"` and inherits `text-primary` from its parent, rendering the correct token color. Any direct use of the static `.svg` file (e.g., in `<Image src="/logoecho.svg">`, email templates, favicon generation, OG images) will render the wrong blue. The two assets are out of sync by design intent.

**Fix:** Either update `logoecho.svg` to use `#0024c1` to match the design token, or add a comment explaining that `logoecho.svg` is the source asset and the TSX component is authoritative for the UI. The static SVG should not be served to users if the color is wrong.

---

## Info

### IN-01: `logout()` Call Site Is a Floating Promise

**File:** `services/frontend/components/layout/sidebar.tsx:90-92`

**Issue:** `onClick={() => logout()}` does not `await` the async function. This creates a floating promise. `@typescript-eslint/no-floating-promises` will flag this. The error and navigation behavior is addressed in CR-02; this finding notes the call-site pattern independently.

**Fix:**
```tsx
onClick={async () => { await logout() }}
```

---

### IN-02: `font-display` Tailwind Utility Relies on `@theme inline` — Verify Build Output

**File:** `services/frontend/components/layout/sidebar.tsx:65` and `services/frontend/app/(auth)/login/page.tsx:144`

**Issue:** `className="font-display"` is used in both files. The `globals.css` `@theme inline` block at line 92 defines `--font-display: var(--font-playfair), 'Georgia', serif`, which in Tailwind v4 CSS-first config generates the `font-display` utility. This should work. However, if the `@theme inline` block is not parsed before the components are compiled, the utility will be missing from the generated CSS and these elements will silently fall through to `font-sans`. This should be verified against the production build output.

**Fix:** Confirm `font-display` appears in the generated CSS. No code change needed if it does.

---

### IN-03: `Logo` Component Has No Accessible Title When Used Non-Decoratively

**File:** `services/frontend/components/ui/logo.tsx:13`

**Issue:** The SVG uses `aria-hidden="true"`. In `sidebar.tsx` the logo is inside a `<Link>` with adjacent text "Editorial Echo" — `aria-hidden` is correct. On the auth pages (`login/page.tsx:143`, `register/page.tsx:78`), the logo appears as a standalone branding element without a wrapping link or an accessible text label that shares the same element. Screen reader users on auth pages receive no brand identity signal from the logo.

**Fix:**
```tsx
// logo.tsx — support optional title for non-decorative contexts
interface LogoProps {
  className?: string
  title?: string
}
export function Logo({ className, title }: LogoProps) {
  return (
    <svg aria-hidden={!title} aria-label={title} ...>
```

---

### IN-04: `text-label-caps` and `text-label` Have Identical CSS Output

**File:** `services/frontend/app/globals.css:129-143`

**Issue:** `.text-label-caps` (lines 129-135) and `.text-label` (lines 136-142) are identical: `font-size: 12px`, `font-weight: 400`, `line-height: 1.0`, `letter-spacing: 0.1em`. The name `text-label-caps` implies uppercase (`text-transform: uppercase`) but does not apply it — uppercase is delegated to the consumer via Tailwind's `uppercase` utility. The two classes are functionally identical, and the naming implies a distinction that does not exist in the CSS. Future maintainers will not understand the intended difference and may use them interchangeably, silently drifting the codebase.

**Fix:** Either add `text-transform: uppercase` to `.text-label-caps` to make the name accurate, or collapse the two classes into one `.text-label` and use Tailwind's `uppercase` utility at call sites.

---

### IN-05: Hanken Grotesk Loaded at Weight 400 Only — `font-medium` and `font-bold` Will Fall Back

**File:** `services/frontend/app/layout.tsx:16-21`

**Issue:** `Hanken_Grotesk` is configured with `weight: ['400']` only. Multiple components use `font-medium` (weight 500) and `font-bold` (weight 700) with the sans-serif font (e.g., button labels, nav active states). For those weights, the browser will not find the loaded font face and will synthesize bold/medium from the 400-weight font (fake bold), or fall back to `system-ui`. The Playfair Display loads both 400 and 700 correctly.

**Fix:**
```ts
const hankenGrotesk = Hanken_Grotesk({
  subsets: ['latin'],
  variable: '--font-hanken',
  display: 'swap',
  weight: ['400', '500', '700'],
})
```

---

_Reviewed: 2026-05-11T12:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
