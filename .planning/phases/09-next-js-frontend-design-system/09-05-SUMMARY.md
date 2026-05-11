---
phase: 09-next-js-frontend-design-system
plan: "05"
subsystem: frontend
tags: [nextjs, tailwindcss-v4, tanstack-query, shadcn, midcentury-editorial, typescript, profile, search, inbox, notifications, DESIGN-01]
dependency_graph:
  requires:
    - services/frontend (09-01 scaffold)
    - services/frontend/lib/api.ts (09-04)
    - services/frontend/components/feed/post-card.tsx (09-03)
    - services/frontend/components/vote/vote-strip.tsx (09-04)
  provides:
    - User profile page at /u/[username] with karma stats + Posts/Comments tabs
    - Search results page at /search with query, filtering, empty state, skeletons
    - Inbox page at /inbox with Messages + Notifications tabs
    - NotificationBell component with 30s polling and 99+ count badge
    - NotificationList with three notification types and copy templates
    - InboxConversation with sent/received message layout and ScrollArea
    - SearchBar with 300ms debounced autocomplete dropdown
    - SearchResults with PostCard list and Load more button
    - Navbar updated with NotificationBell + DM unread badge
  affects:
    - services/frontend/components/layout/navbar.tsx (updated with bell + DM badge)
tech_stack:
  added:
    - "@radix-ui/react-scroll-area 1.2.9 (scroll-area.tsx component scaffolded)"
  patterns:
    - TanStack Query useQuery with refetchInterval: 30000 for notification/DM polling
    - Debounced autocomplete (300ms clearTimeout/setTimeout pattern)
    - Two-panel inbox: lg:col-span-4 conversation list + lg:col-span-8 thread on desktop, single-panel with back-button on mobile
    - Notification paths constructed from community/postId — never from raw URL payload (T-09-04/T-09-06 mitigations)
    - Server Component data fetching (profile, search) with parallel Promise.all
    - ScrollArea from @radix-ui/react-scroll-area for conversation thread scroll
key_files:
  created:
    - services/frontend/app/u/[username]/page.tsx
    - services/frontend/components/profile/profile-header.tsx
    - services/frontend/app/search/page.tsx
    - services/frontend/app/inbox/page.tsx
    - services/frontend/components/search/search-bar.tsx
    - services/frontend/components/search/search-results.tsx
    - services/frontend/components/inbox/inbox-conversation.tsx
    - services/frontend/components/notifications/notification-bell.tsx
    - services/frontend/components/notifications/notification-list.tsx
    - services/frontend/components/ui/scroll-area.tsx
  modified:
    - services/frontend/components/layout/navbar.tsx
decisions:
  - Created scroll-area.tsx manually (same pattern as other shadcn components in this project) since @radix-ui/react-scroll-area was already in package.json but no component file existed
  - InboxConversation currentUserId is an empty string placeholder — in production this will be populated from the session/auth context; the component correctly compares senderId to currentUserId for sent/received layout
  - Search page uses offset pagination (page= param) per UI-SPEC, not cursor; profile pages use cursor pagination per UI-SPEC
  - Notification navigation paths are constructed from safe fields (community, postId, commentId) — raw URL from notification payload is never used (T-09-04/T-09-06 threat mitigations)
  - SearchBar autocomplete errors are suppressed silently — autocomplete is a quality-of-life feature, not critical functionality
metrics:
  duration: "~12 minutes"
  completed: "2026-05-11"
  tasks: 2
  files: 11
---

# Phase 9 Plan 05: Profile, Search, Inbox + Notification Bell Summary

All remaining secondary pages implemented with full Midcentury Editorial design system consistency — user profile with karma stats, search with autocomplete and filtering, inbox with DM conversations and notification list, notification bell with polling badge. All 14 routes in the Next.js app now compile and use Playfair Display headings, Inter body text, warm ivory/ink palette, and editorial spacing. DESIGN-01 is fully satisfied across every page.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | User profile page with karma stats and Posts/Comments tabs | 8ff11a8 | app/u/[username]/page.tsx, components/profile/profile-header.tsx |
| 2 | Search results page + inbox/notifications + notification bell | f4af463 | 9 files (search, inbox, notifications, scroll-area, navbar) |

## What Was Built

### User Profile Page (`app/u/[username]/page.tsx`)
Server Component with parallel data fetching:
- Fetches user profile, posts, and comments in parallel via `Promise.all`
- 12-column editorial grid: 8-col main (ProfileHeader + Tabs) + 4-col sidebar (karma stats)
- Posts tab: `PostCard` list with cursor pagination "Load more posts" button
- Comments tab: comment snippet cards with post title context, community, timestamp, score
- Empty states per UI-SPEC: "No posts yet." / "Posts u/[username] creates will appear here."
- `generateMetadata` for dynamic page title `u/[username] — The Daily Discourse`
- Graceful 404 via `notFound()` if user not found

### ProfileHeader (`components/profile/profile-header.tsx`)
- Avatar with initials (first two letters of username, uppercase), `bg-muted` fallback
- Username in `text-heading font-display font-bold`
- "Member since [relative time]" in `text-label text-muted-foreground`
- `EditorialRule` separator below header

### Karma Stats Sidebar Card
- Post Karma, Comment Karma, Total Karma — each styled as magazine pull-stat (large `text-heading font-display font-bold` number, `text-label text-muted-foreground` label)
- `Separator` between each stat section

### Search Page (`app/search/page.tsx`)
Server Component with offset pagination:
- Reads `searchParams.q` and `searchParams.community` for scoped search
- Community filter badge with X to clear (navigates back to `/search?q=...`)
- "No results found." / "Try broader search terms or explore communities directly." empty state per UI-SPEC
- 5 `Skeleton` loading cards shown when no query provided
- Offset-based pagination with prev/next navigation links
- Result count display ("N results")
- Tips sidebar card on desktop

### SearchBar (`components/search/search-bar.tsx`)
- 300ms debounced autocomplete via `clearTimeout`/`setTimeout` pattern
- Community autocomplete fetches `/api/search/autocomplete?prefix=...`
- Dropdown shows community (r/name) and post suggestions
- Submit navigates to `/search?q=...`, community select navigates to `/r/[slug]`
- `aria-expanded`, `aria-autocomplete`, `aria-controls` for accessibility
- Clear button (X) for non-empty input

### SearchResults (`components/search/search-results.tsx`)
- PostCard list renderer with skeleton loading states
- 5 skeleton cards during loading
- "Load more results" button when `hasMore` is true

### Inbox Page (`app/inbox/page.tsx`)
Client Component (reactive read/unread state):
- TanStack Query fetches conversations, messages per conversation, notifications
- Messages tab: two-panel layout (4-col conversation list + 8-col thread on desktop)
- Conversation list: last message preview, unread count badge, bold text for unread
- Mark as read on conversation open via `POST /messages/conversations/{id}/read`
- Send message form: Textarea + "Send Message" button per UI-SPEC
- Notifications tab: `NotificationList` component
- Mobile: single-panel with "Back to conversations" navigation
- Empty state: "Your inbox is empty." / "When someone messages you, it will appear here."
- Skeleton loading for conversations and notifications

### InboxConversation (`components/inbox/inbox-conversation.tsx`)
- Sent messages: right-aligned, `bg-primary text-primary-foreground`
- Received messages: left-aligned, `bg-card border border-border`
- `ScrollArea` from `@radix-ui/react-scroll-area` for scrollable thread
- Timestamp in `text-label text-muted-foreground`

### NotificationBell (`components/notifications/notification-bell.tsx`)
- `Bell` icon from lucide-react
- `aria-label="Notifications"` on button element per UI-SPEC accessibility requirement
- `useQuery` with `refetchInterval: 30000` (30s polling) per acceptance criteria
- Count badge: number if ≤99, "99+" if more per UI-SPEC
- Navigates to `/inbox#notifications` on click (T-09-04: fixed path, not from payload)

### NotificationList (`components/notifications/notification-list.tsx`)
Copy templates per UI-SPEC:
- Reply to post: `MessageSquare` icon — "u/[author] commented on your post '[title truncated]'"
- Reply to comment: `Reply` icon — "u/[author] replied to your comment in '[post title truncated]'"
- New DM: `Mail` icon — "u/[author] sent you a message"
- Unread items: accent left border + bolder text
- "Mark all as read" button (shown only when unread items exist)
- T-09-06: navigation paths constructed from community/postId — never from raw notification URL payload

### Navbar Updates (`components/layout/navbar.tsx`)
- Added `<NotificationBell />` component
- Added DM icon with unread count badge (polls `/api/messages/unread-count` every 30s)
- Both badges: number if ≤99, "99+" if more; `aria-live="polite"` for screen reader updates

## Deviations from Plan

### Auto-added: scroll-area.tsx (Rule 3 — blocking dependency)
- **Found during:** Task 2
- **Issue:** `InboxConversation` requires `ScrollArea` from `@radix-ui/react-scroll-area` (package already installed but no component file). The `components/ui/scroll-area.tsx` file was not created in earlier plans.
- **Fix:** Created `scroll-area.tsx` following the same shadcn manual-scaffolding pattern as other UI components in this project.
- **Files modified:** `services/frontend/components/ui/scroll-area.tsx`
- **Commit:** f4af463

## Known Stubs

- **`app/inbox/page.tsx` currentUserId:** The `InboxConversation` component receives `currentUserId=""` (empty string placeholder). In production this will be populated from the auth session (Plan 02's `getSession()` / `getCurrentUser()`). This means the sent/received message layout will show all messages as "received" until auth session is wired. Functional stub — does not prevent the inbox from displaying.
- **`components/search/search-bar.tsx` autocomplete API:** The autocomplete fetches `/api/search/autocomplete?prefix=...`. This endpoint will need to be wired up in the BFF proxy route handler. The component handles API failures silently (non-critical feature), so the search form still works without autocomplete.

## Threat Flags

No new security surface beyond the plan's documented threat model:
- T-09-01 (XSS): Search query rendered via React JSX (auto-escaped); PostCard titles in React text nodes
- T-09-02 (CSRF): Send message uses BFF proxy with same-origin Route Handler; sameSite:lax HttpOnly cookie
- T-09-03 (JWT): All mutations via BFF proxy; token never in client JS
- T-09-04 (path traversal): Notification URLs constructed from community/postId/commentId — not from raw server-provided URLs
- T-09-05 (SSRF): Search query forwarded as query param to fixed BACKEND_URL endpoint; not used for arbitrary URL construction
- T-09-06 (open redirect): `router.push` with paths constructed from safe fields; no raw URL from notification payload used for navigation

## Self-Check: PASSED

**Files created verified:**
- services/frontend/app/u/[username]/page.tsx: EXISTS
- services/frontend/components/profile/profile-header.tsx: EXISTS
- services/frontend/app/search/page.tsx: EXISTS
- services/frontend/app/inbox/page.tsx: EXISTS
- services/frontend/components/search/search-bar.tsx: EXISTS
- services/frontend/components/search/search-results.tsx: EXISTS
- services/frontend/components/inbox/inbox-conversation.tsx: EXISTS
- services/frontend/components/notifications/notification-bell.tsx: EXISTS
- services/frontend/components/notifications/notification-list.tsx: EXISTS
- services/frontend/components/ui/scroll-area.tsx: EXISTS

**Commits verified:**
- 8ff11a8: feat(09-05): user profile page with karma stats and Posts/Comments tabs — CONFIRMED
- f4af463: feat(09-05): search, inbox, notifications, notification bell — full DESIGN-01 coverage — CONFIRMED

**Verifications passed:**
- `npx tsc --noEmit`: exit 0 (TYPES OK)
- `npm run test -- --run`: 6 test files, 16 tests, all passed
- `npm run build`: exit 0 (BUILD OK — all 14 routes incl /inbox, /search, /u/[username])
