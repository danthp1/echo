import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import type { PostsPage } from '@/lib/types'
import { HomeBentoGrid } from '@/components/feed/home-bento-grid'

export const metadata: Metadata = {
  title: 'Editorial Echo',
  description: 'Soft Precision News — a curated editorial community',
}

function getEditorialDate() {
  const now = new Date()
  const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
  const months = [
    'January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December',
  ]
  return `${weekdays[now.getDay()]}, ${months[now.getMonth()]} ${now.getDate()}`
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

export default async function HomePage() {
  const dateLabel = getEditorialDate()

  let postsPage: PostsPage = { posts: [], hasMore: false }
  try {
    const res = await fetchWithAuth(`${BACKEND_URL}/api/posts?sort=hot&limit=5`)
    if (res.ok) {
      postsPage = await res.json()
    }
  } catch {
    // Backend unreachable — render empty state silently (do NOT call notFound())
  }

  return (
    <main className="min-h-screen py-[var(--space-2xl)]">
      <div className="max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)] md:px-[var(--space-3xl)]">
        {/* Masthead */}
        <section className="border-b border-border pb-6 mb-12">
          <h1 className="text-[40px] md:text-[64px] font-display font-bold text-foreground leading-[1.1] tracking-[-0.02em]">
            Today&apos;s Edition
          </h1>
          <p className="text-body text-muted-foreground">
            Curated insights for the modern intellect. {dateLabel}.
          </p>
        </section>

        {/* Animated bento grid — Client Component */}
        <HomeBentoGrid posts={postsPage.posts} />
      </div>
    </main>
  )
}
