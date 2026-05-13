import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import { FeedList } from '@/components/feed/feed-list'
import { SortBar } from '@/components/feed/sort-bar'
import type { PostsPage } from '@/lib/types'

export const metadata: Metadata = {
  title: 'All Posts — Editorial Echo',
  description: 'Every post across all communities.',
}

interface PageProps {
  searchParams: Promise<{ sort?: string; range?: string }>
}

export default async function AllPage({ searchParams }: PageProps) {
  const { sort = 'new', range = 'week' } = await searchParams

  const postsParams = new URLSearchParams({ sort, limit: '20' })
  if (sort === 'top') postsParams.set('range', range)

  let postsPage: PostsPage = { posts: [], hasMore: false }
  try {
    const cookieStore = await cookies()
    const token = cookieStore.get('session')?.value
    const headers: HeadersInit = token ? { Authorization: `Bearer ${token}` } : {}
    const res = await fetch(`${BACKEND_URL}/api/posts?${postsParams.toString()}`, {
      headers,
      next: { revalidate: 0 },
    })
    if (res.ok) postsPage = await res.json()
  } catch {
    // Backend unreachable — render empty state gracefully
  }

  return (
    <main className="py-[var(--space-2xl)]">
      <div className="max-w-[var(--content-width)] mx-auto px-[var(--space-md)]">
        <h1 className="text-headline font-display font-bold mb-2">All Posts</h1>
        <p className="text-body text-muted-foreground mb-8">
          Every post across all communities.
        </p>
        <SortBar
          currentSort={sort as 'hot' | 'new' | 'top'}
          currentRange={range as 'day' | 'week' | 'month' | 'year' | 'all'}
        />
        <div className="mt-[var(--space-lg)]">
          <FeedList
            posts={postsPage.posts}
            hasMore={postsPage.hasMore}
            cursor={postsPage.cursor}
            community=""
            sort={sort}
            emptyHeading="Nothing here yet."
            emptyBody="All communities are quiet. Be the first to post."
          />
        </div>
      </div>
    </main>
  )
}
