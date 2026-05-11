import { notFound } from 'next/navigation'
import Link from 'next/link'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import { EditorialRule } from '@/components/ui/editorial-rule'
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
    <main
      className="mx-auto"
      style={{
        maxWidth: 'var(--page-max-width)',
        paddingLeft: 'var(--space-md)',
        paddingRight: 'var(--space-md)',
        paddingTop: 'var(--space-2xl)',
        paddingBottom: 'var(--space-2xl)',
      }}
    >
      <EditorialRule />
      <h1 className="text-display font-display font-bold text-foreground" style={{ marginBottom: 'var(--space-sm)' }}>
        Communities
      </h1>
      <p className="text-body text-muted-foreground" style={{ marginBottom: 'var(--space-md)' }}>
        Discover and join communities on The Daily Discourse.
      </p>
      <EditorialRule label="All Communities" />

      {communities.length === 0 ? (
        <div
          className="text-center border border-dashed border-border"
          style={{
            paddingTop: 'var(--space-2xl)',
            paddingBottom: 'var(--space-2xl)',
            borderRadius: 'var(--radius)',
          }}
        >
          <p className="text-body text-muted-foreground" style={{ marginBottom: 'var(--space-md)' }}>
            No communities yet.
          </p>
          <Link
            href="/r/create"
            className="text-accent underline underline-offset-2 text-label"
          >
            Create the first community
          </Link>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2" style={{ gap: 'var(--space-md)' }}>
          {communities.map((c) => (
            <Link
              key={c.id}
              href={`/r/${c.slug}`}
              className="block border border-border bg-card hover:border-primary transition-colors"
              style={{ borderRadius: 'var(--radius)', padding: 'var(--space-lg)' }}
            >
              <h2
                className="text-heading font-display font-semibold text-foreground"
                style={{ marginBottom: 'var(--space-xs)' }}
              >
                r/{c.slug}
              </h2>
              {c.description && (
                <p
                  className="text-label text-muted-foreground line-clamp-2"
                  style={{ marginBottom: 'var(--space-sm)' }}
                >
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
