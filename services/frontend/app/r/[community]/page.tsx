import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { notFound, redirect } from 'next/navigation'
import { FeedList } from '@/components/feed/feed-list'
import { SortBar } from '@/components/feed/sort-bar'
import { CommunitySidebar } from '@/components/community/community-sidebar'
import { Separator } from '@/components/ui/separator'
import { EditorialRule } from '@/components/ui/editorial-rule'
import type { Community, PostsPage } from '@/lib/types'
import { BACKEND_URL } from '@/lib/api'
// WR-01: Removed local BACKEND_URL declaration — was falling back to 'http://localhost:8080'
// which diverges from the module-level default 'http://traefik:80' used everywhere else.

interface PageProps {
  params: Promise<{ community: string }>
  searchParams: Promise<{ sort?: string; range?: string; cursor?: string }>
}

export async function generateMetadata({ params }: PageProps): Promise<Metadata> {
  const { community } = await params
  return { title: `r/${community} — The Daily Discourse` }
}

async function fetchWithAuth(url: string) {
  const cookieStore = await cookies()
  const sessionToken = cookieStore.get('session')?.value

  const headers: HeadersInit = {}
  if (sessionToken) {
    headers['Authorization'] = `Bearer ${sessionToken}`
  }

  return fetch(url, { headers, next: { revalidate: 0 } })
}

export default async function CommunityPage({ params, searchParams }: PageProps) {
  const { community } = await params
  const { sort = 'hot', range = 'week', cursor } = await searchParams

  // Fetch community data
  // - Network error (ENOTFOUND traefik in local dev) → notFound()
  // - 401 Unauthorized → redirect to login (Traefik JWT middleware protects this route)
  // - 404 → notFound()
  // - Other non-OK → throw (unexpected server error, shown as error page)
  let communityRes: Response
  try {
    communityRes = await fetchWithAuth(
      `${BACKEND_URL}/api/communities/${community}`
    )
  } catch {
    // Backend unreachable (e.g. local dev without Docker) — treat as not found
    notFound()
  }

  if (communityRes.status === 401) {
    redirect(`/login?next=/r/${community}`)
  }

  if (communityRes.status === 404) {
    notFound()
  }

  if (!communityRes.ok) {
    throw new Error(`Failed to fetch community: ${communityRes.status}`)
  }

  const communityData: Community = await communityRes.json()

  // Fetch posts — catch network errors gracefully
  const postsParams = new URLSearchParams({
    community,
    sort,
    ...(sort === 'top' && { range }),
    ...(cursor && { cursor }),
  })

  let postsPage: PostsPage = { posts: [], hasMore: false }
  try {
    const postsRes = await fetchWithAuth(
      `${BACKEND_URL}/api/posts?${postsParams.toString()}`
    )
    if (postsRes.ok) {
      postsPage = await postsRes.json()
    }
  } catch {
    // Network error — render with empty posts
  }

  return (
    <main className="min-h-screen py-[var(--space-2xl)]">
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-[var(--space-xl)] max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)] lg:px-[var(--space-xl)]">
        {/* Main content — 8 columns */}
        <div className="lg:col-span-8 space-y-[var(--space-lg)]">
          {/* Community header */}
          <header>
            <h1 className="text-display font-display font-bold text-foreground mb-2">
              r/{community}
            </h1>
            {communityData.description && (
              <p className="text-body text-muted-foreground line-clamp-2">
                {communityData.description}
              </p>
            )}
          </header>

          <Separator />

          {/* Editorial rule before feed */}
          <EditorialRule label="Feed" />

          {/* Sort bar */}
          <SortBar
            currentSort={sort as 'hot' | 'new' | 'top'}
            currentRange={range as 'day' | 'week' | 'month' | 'year' | 'all'}
          />

          {/* Feed */}
          <FeedList
            posts={postsPage.posts}
            hasMore={postsPage.hasMore}
            cursor={postsPage.cursor}
            community={community}
            sort={sort}
          />
        </div>

        {/* Sidebar — 4 columns */}
        <aside className="lg:col-span-4">
          <CommunitySidebar community={communityData} />
        </aside>
      </div>
    </main>
  )
}
