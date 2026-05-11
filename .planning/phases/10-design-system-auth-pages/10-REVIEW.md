---
phase: 10-design-system-auth-pages
reviewed: 2026-05-11T00:00:00Z
depth: standard
files_reviewed: 9
files_reviewed_list:
  - services/frontend/components/ui/logo.tsx
  - services/frontend/app/globals.css
  - services/frontend/components/layout/sidebar.tsx
  - services/frontend/components/layout/bottom-nav.tsx
  - services/frontend/app/layout.tsx
  - services/frontend/app/(auth)/layout.tsx
  - services/frontend/app/(auth)/login/page.tsx
  - services/frontend/app/(auth)/register/page.tsx
  - services/frontend/lib/auth-client.ts
findings:
  critical: 3
  warning: 5
  info: 4
  total: 12
status: issues_found
---

# Phase 10: Code Review Report

**Reviewed:** 2026-05-11T00:00:00Z
**Depth:** standard
**Files Reviewed:** 9
**Status:** issues_found

## Summary

This phase delivers the design system foundation (CSS tokens, typography, Tailwind v4 theme), layout shell (root layout, sidebar, bottom nav), auth page pair (login/register), and the client-side auth utility. The visual and structural work is largely solid. Three blockers require fixing before this code ships: an open redirect bypass in the login page, a logout call that silently discards errors and leaves the session cookie alive, and a password-strength mismatch that misleads users. Five warnings cover a React Query anti-pattern, missing ARIA attributes, an `aria-label` / `sr-only` redundancy, duplicate CSS class definitions, and an unguarded `decodeURIComponent` call. Four info items cover minor quality concerns.

---

## Critical Issues

### CR-01: Open Redirect — `decodeURIComponent` Applied Before Protocol Check

**File:** `services/frontend/app/(auth)/login/page.tsx:62-64`

**Issue:** The `from` parameter is validated with `startsWith('/')` and `!includes('://')` _before_ calling `decodeURIComponent`. An attacker can bypass this check by encoding the colon: `?from=%2F%2Fevil.com%2Fpath` passes `startsWith('/')` and does not contain `://` as a raw string. After `decodeURIComponent` it becomes `//evil.com/path`, which browsers treat as a protocol-relative URL. `router.push('//evil.com/path')` will navigate off-site. The validation and decode order must be swapped — decode first, then validate.

**Fix:**
```ts
const rawFrom = searchParams.get('from')
// Decode FIRST, then validate — never validate the encoded form
const decoded = rawFrom ? decodeURIComponent(rawFrom) : null
const redirectTo =
  decoded &&
  decoded.startsWith('/') &&
  !decoded.startsWith('//') &&  // block protocol-relative URLs
  !decoded.includes('://')
    ? decoded
    : '/'
router.push(redirectTo)
```

---

### CR-02: Logout Swallows Errors — Session Cookie May Survive

**File:** `services/frontend/lib/auth-client.ts:33-35`

**Issue:** `logout()` fires a POST to `/api/auth/logout` with no error handling and no `await` on the result. If the network request fails or the server returns a non-2xx response, the function returns normally and the caller (sidebar Sign Out button) receives no signal. The UI shows the user as signed out while the HttpOnly session cookie remains valid on the server. This means the user's session is not actually terminated — a subsequent tab still has an authenticated session.

Two compounding problems:
1. The function `await`s the fetch (correct) but never checks `response.ok`.
2. The call site in `sidebar.tsx:90` is `onClick={() => logout()}` — the returned Promise is not awaited, so even a thrown error is an unhandled promise rejection.

**Fix:**
```ts
// lib/auth-client.ts
export async function logout(): Promise<void> {
  const response = await fetch('/api/auth/logout', { method: 'POST' })
  if (!response.ok) {
    throw new Error(`Logout failed: ${response.status}`)
  }
}

// sidebar.tsx — handle the promise
onClick={async () => {
  try {
    await logout()
    router.push('/login')
    router.refresh()
  } catch {
    // surface error to the user (toast, etc.)
  }
}}
```

---

### CR-03: Password Hint Contradicts Schema — Users Accept Weak Passwords

**File:** `services/frontend/app/(auth)/register/page.tsx:147-149`

**Issue:** The hint text reads "Must be at least 8 characters long." but the zod schema at line 27 enforces `min(6, ...)`. A user who reads the hint, enters an 8-character password, then updates the UI to 7 characters will see no error — the form submits, but the message told them the minimum is 8. The inverse is equally broken: a user typing exactly 6 or 7 characters gets no client-side error, yet the hint says they are below the required length. The frontend and the displayed requirement are out of sync.

Either raise the schema minimum to 8 (the correct security floor — NIST 800-63B recommends ≥8) or change the hint to "at least 6 characters." The schema should be the source of truth.

**Fix:**
```ts
// register/page.tsx — raise schema to match UX promise
password: z.string().min(8, 'Password must be at least 8 characters.'),

// and remove the static hint paragraph (line 147-149)
// so the dynamic zod error message is the single source of truth
```

---

## Warnings

### WR-01: React Query `queryFn` Wraps an Already-Promise-Returning Function Unnecessarily — and Stale Auth Data Persists

**File:** `services/frontend/components/layout/sidebar.tsx:47-51`

**Issue:** `queryFn: () => getCurrentUser()` wraps the call in an arrow function, but `getCurrentUser` is already an `async` function that returns `Promise<User | null>`. This is harmless on its own, but the real issue is the absence of a `staleTime` or `gcTime` override. The global stale time from `providers.tsx` is 60 seconds. This means after a logout, the sidebar will show stale user data (old username, Sign Out button) for up to 60 seconds before the query re-fetches. Because `logout()` in `auth-client.ts` does not call `queryClient.invalidateQueries(['auth', 'me'])`, the cache is never explicitly invalidated.

**Fix:**
```ts
// sidebar.tsx — set staleTime to 0 for auth queries so they always re-fetch
const { data: user } = useQuery({
  queryKey: ['auth', 'me'],
  queryFn: getCurrentUser,   // pass directly, no wrapper needed
  retry: false,
  staleTime: 0,
})

// auth-client.ts logout — invalidate the query after successful logout
// (requires queryClient to be accessible; easiest via the hook in the caller)
// In sidebar.tsx:
const queryClient = useQueryClient()
onClick={async () => {
  await logout()
  queryClient.setQueryData(['auth', 'me'], null)
  router.push('/login')
  router.refresh()
}}
```

---

### WR-02: Bottom Nav Label Text Is `sr-only` — Sighted Users See No Text Labels

**File:** `services/frontend/components/layout/bottom-nav.tsx:47`

**Issue:** Each nav item wraps the label in `<span className="sr-only">` (screen-reader only), meaning sighted users see only the icon with no text. For accessibility and usability the label should be visible. The `aria-label` on the `<Link>` at line 38 already provides the label to assistive technology — the `sr-only` span is then both redundant (duplicate aria label) and harmful (hides the label from sighted users). The intent appears to be icon+label visible navigation (matching sidebar), but the current implementation hides all labels.

**Fix:**
```tsx
// Remove sr-only; the span should be visible text
<Icon className="h-5 w-5" aria-hidden="true" />
<span className="text-xs">{label}</span>

// Remove the duplicate aria-label on the Link — the visible text is sufficient
<Link key={href} href={href} className={...}>
```

---

### WR-03: `aria-invalid` Not Paired With `aria-describedby` — Screen Readers Cannot Find the Error

**File:** `services/frontend/app/(auth)/login/page.tsx:88, 105` and `services/frontend/app/(auth)/register/page.tsx:109, 127, 144`

**Issue:** The inputs set `aria-invalid={!!errors.field}` when there is an error, which correctly signals an invalid state to assistive technology. However, the error message paragraphs have no `id` and the inputs have no `aria-describedby` pointing to them. A screen reader announces "this field is invalid" but cannot programmatically locate the error message text. The user must navigate manually to find what is wrong.

**Fix:**
```tsx
// For each field, add id to error paragraph and aria-describedby to input:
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

**Issue:** `.text-headline` (lines 109-114) and `.text-heading` (lines 115-120) are defined with identical property sets: `font-family: var(--font-display)`, `font-size: 32px`, `font-weight: 700`, `line-height: 1.3`. Two divergent names that map to the same styles will create maintenance confusion — developers will not know which to use and future changes will need to be made in two places. This is a correctness risk: one definition will be updated while the other drifts.

**Fix:** Remove one definition. If both names are needed for semantic clarity (e.g., page-level heading vs editorial headline), give them distinct values. Otherwise eliminate `.text-heading` and update any usages to `.text-headline`.

---

### WR-05: Auth Layout Applies `z-50` Over Everything Including Dialogs and Toasts

**File:** `services/frontend/app/(auth)/layout.tsx:7`

**Issue:** The auth layout wrapper is `fixed inset-0 z-50 bg-background`. `z-50` is the top of the standard Tailwind z-index scale. If any dialog, toast, or dropdown is rendered inside the `(auth)` route group, it will stack _below_ this wrapper or fight for z-index supremacy (since they also use high z-index values). More critically, the auth pages sit inside the root layout which already renders `<Sidebar className="hidden md:flex" />` — the sidebar is `z-40`. On desktop, if a user navigates to `/login` directly (no `hidden md:flex` suppression logic), the sidebar renders under the auth overlay. This is likely intentional — but the `z-50` full-screen fixed overlay also means `back` navigation from auth pages will briefly show the auth overlay stacked above the next route's content during the transition.

**Fix:** Either move auth pages fully outside the root layout (separate root layout file without sidebar/bottom-nav), or use a route group that does not inherit the shell layout — the current `(auth)/layout.tsx` approach is the right mechanism, but the root layout unconditionally renders `<Sidebar>` and `<BottomNav>` which will briefly flash underneath the auth overlay on slow renders. A cleaner approach:
```tsx
// app/(auth)/layout.tsx — suppress the root shell elements
// Either place (auth) outside the root layout subtree,
// or change z-50 to z-[100] so it reliably covers any stacking context.
// The lowest-risk fix is raising the z-index:
<div className="fixed inset-0 z-[100] bg-background overflow-y-auto">
```

---

## Info

### IN-01: `logout()` in Sidebar Called Without Awaiting — Lint Warning Risk

**File:** `services/frontend/components/layout/sidebar.tsx:90-92`

**Issue:** `onClick={() => logout()}` does not `await` the async function. This creates a floating promise. Most linters with `@typescript-eslint/no-floating-promises` will flag this. The return value (and any thrown error) is silently discarded. Addressed structurally in CR-02, but the call site pattern itself should be corrected independently.

**Fix:** Use an async handler:
```tsx
onClick={async () => { await logout() }}
```

---

### IN-02: `font-display` Utility Class Referenced Without Being a Tailwind Token

**File:** `services/frontend/components/layout/sidebar.tsx:65` and `services/frontend/app/(auth)/login/page.tsx:144`

**Issue:** `className="font-display"` is used in both files. The `@theme inline` block in `globals.css` defines `--font-display` under `--font-display` (line 92), which maps to the Tailwind utility `font-display`. This is correct for Tailwind v4. However, the `globals.css` @theme block at line 93 names the key `--font-sans` (not `--font-body`), yet sidebar.tsx references `font-sans` in no visible class — the issue is that no `font-serif` or custom display alias is declared via the standard Tailwind `fontFamily` key path. Confirm this renders with the Playfair font in the actual Tailwind v4 build — if `--font-display` is only defined in `:root` CSS variables and not via `@theme`, the utility `font-display` may not be generated.

**Fix:** Verify in the built CSS that `font-display` utility exists. The `@theme inline` block does include `--font-display: var(--font-playfair), 'Georgia', serif` at line 92, which in Tailwind v4 CSS-first mode generates `font-display` — this should work, but warrants a build verification.

---

### IN-03: `Logo` Component Has No Accessible Title or `role` When Used Non-Decoratively

**File:** `services/frontend/components/ui/logo.tsx:13`

**Issue:** The SVG uses `aria-hidden="true"` which is correct when the logo is purely decorative (adjacent text labels it). In `sidebar.tsx:63-66` the logo is inside a `<Link href="/">` that has the adjacent text "Editorial Echo" — `aria-hidden` is correct here. However, in `login/page.tsx:143` and `register/page.tsx:78`, the logo appears in a branding block _without_ an adjacent text label directly on the same element (the `<h1>` is a sibling, not a parent). The link itself is absent — the logo is a standalone branding element. With `aria-hidden="true"` it contributes nothing to the a11y tree, which means screen reader users on the auth pages receive no brand signal at all from the logo. This is a minor but real omission.

**Fix:** On auth pages, either wrap in a visually-hidden caption or pass an optional `title` prop to the SVG:
```tsx
// In logo.tsx, support optional title:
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

**Issue:** `.text-label-caps` (lines 129-135) and `.text-label` (lines 136-142) are identical: both set `font-size: 12px`, `font-weight: 400`, `line-height: 1.0`, `letter-spacing: 0.1em`. The name `text-label-caps` implies uppercase styling (`text-transform: uppercase`) but does not apply it — uppercase is left to the consumer via Tailwind's `uppercase` utility. This means the two classes are functionally identical, and the naming promises a distinction (caps vs no caps) that does not exist in the CSS. Future maintainers will not understand the intended difference and may apply `text-label` where `text-label-caps` is expected without visual change, silently drifting the codebase.

**Fix:** Either add `text-transform: uppercase` to `.text-label-caps` to make the name accurate, or collapse the two classes into one `.text-label` and use Tailwind's `uppercase` utility at the call site when needed.

---

_Reviewed: 2026-05-11T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
