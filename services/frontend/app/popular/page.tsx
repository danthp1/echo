import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import { FeedList } from '@/components/feed/feed-list'
import type { PostsPage } from '@/lib/types'

export const metadata: Metadata = {
  title: 'Popular — Editorial Echo',
  description: 'The most discussed posts across all communities.',
}

export default async function PopularPage() {
  let postsPage: PostsPage = { posts: [], hasMore: false }
  try {
    const cookieStore = await cookies()
    const token = cookieStore.get('session')?.value
    const headers: HeadersInit = token ? { Authorization: `Bearer ${token}` } : {}
    const res = await fetch(`${BACKEND_URL}/api/posts?sort=hot&limit=20`, {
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
        <h1 className="text-headline font-display font-bold mb-2">Popular</h1>
        <p className="text-body text-muted-foreground mb-8">
          The most discussed posts across all communities.
        </p>
        <FeedList
          posts={postsPage.posts}
          hasMore={postsPage.hasMore}
          cursor={postsPage.cursor}
          community=""
          sort="hot"
          emptyHeading="Nothing popular yet."
          emptyBody="Post something great and watch it rise."
        />
      </div>
    </main>
  )
}
