import { notFound } from 'next/navigation'
import Link from 'next/link'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import type { Community } from '@/lib/types'

export const metadata = { title: 'Communities — The Daily Discourse' }

async function fetchCommunities(): Promise<Community[]> {
  const cookieStore = await cookies()
  const session = cookieStore.get('session')?.value
  const headers: HeadersInit = session ? { Authorization: `Bearer ${session}` } : {}
  try {
    const res = await fetch(`${BACKEND_URL}/api/communities`, {
      headers,
      next: { revalidate: 60 },
    })
    if (!res.ok) return []
    const data = await res.json()
    return Array.isArray(data) ? data : (data.communities ?? [])
  } catch {
    return []
  }
}

export default async function CommunitiesPage() {
  const communities = await fetchCommunities()

  return (
    <main className="mx-auto px-4 py-10" style={{ maxWidth: 'var(--page-max-width)' }}>
      <h1 className="text-heading font-display font-bold text-foreground mb-2">
        Communities
      </h1>
      <p className="text-body text-muted-foreground mb-8">
        Discover and join communities on The Daily Discourse.
      </p>

      {communities.length === 0 ? (
        <div className="text-center py-16 border border-dashed border-border rounded-sm">
          <p className="text-body text-muted-foreground mb-4">No communities yet.</p>
          <Link
            href="/r/create"
            className="text-accent underline underline-offset-2 text-label"
          >
            Create the first community
          </Link>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {communities.map((c) => (
            <Link
              key={c.id}
              href={`/r/${c.slug}`}
              className="block border border-border rounded-sm p-5 bg-card hover:border-accent transition-colors"
            >
              <h2 className="text-heading font-display font-semibold text-foreground mb-1">
                r/{c.slug}
              </h2>
              {c.description && (
                <p className="text-label text-muted-foreground line-clamp-2 mb-2">
                  {c.description}
                </p>
              )}
              <span className="text-label text-muted-foreground">
                {c.memberCount?.toLocaleString() ?? 0} members
              </span>
            </Link>
          ))}
        </div>
      )}
    </main>
  )
}
