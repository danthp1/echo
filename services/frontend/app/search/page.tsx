import type { Metadata } from 'next'
import Link from 'next/link'
import { X } from 'lucide-react'
import { BACKEND_URL } from '@/lib/api'
import { PostCard } from '@/components/feed/post-card'
import { Skeleton } from '@/components/ui/skeleton'
import { Card, CardContent } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { EditorialRule } from '@/components/ui/editorial-rule'
import type { Post } from '@/lib/types'

interface SearchPageProps {
  searchParams: Promise<{
    q?: string
    community?: string
    page?: string
  }>
}

interface SearchResponse {
  results: Post[]
  total: number
  page: number
  pageSize: number
}

export async function generateMetadata({
  searchParams,
}: SearchPageProps): Promise<Metadata> {
  const { q } = await searchParams
  return {
    title: q ? `Search: ${q} — The Daily Discourse` : 'Search — The Daily Discourse',
  }
}

export default async function SearchPage({ searchParams }: SearchPageProps) {
  const { q = '', community = '', page = '1' } = await searchParams
  const pageNum = Math.max(1, parseInt(page, 10) || 1)
  const pageSize = 10

  // Build search URL with optional community scope filter
  const searchUrl = q
    ? `${BACKEND_URL}/api/search?q=${encodeURIComponent(q)}${community ? `&community=${encodeURIComponent(community)}` : ''}&page=${pageNum}&pageSize=${pageSize}`
    : null

  const data: SearchResponse | null = searchUrl
    ? await fetch(searchUrl, { cache: 'no-store' })
        .then((res) => (res.ok ? (res.json() as Promise<SearchResponse>) : null))
        .catch(() => null)
    : null

  const results: Post[] = data?.results ?? []
  const total = data?.total ?? 0
  const totalPages = Math.ceil(total / pageSize)
  const hasResults = results.length > 0

  return (
    <main className="min-h-screen bg-background py-[var(--space-xl)]">
      <div
        className="grid grid-cols-1 lg:grid-cols-12 gap-[var(--space-xl)] max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)] lg:px-[var(--space-xl)]"
      >
        {/* Results area: 8 cols */}
        <div className="lg:col-span-8">
          {/* Editorial rule header */}
          <EditorialRule label="Search" />

          {/* Header */}
          <div className="mb-6">
            {q ? (
              <h1 className="text-heading font-display font-bold text-foreground">
                Results for &ldquo;{q}&rdquo;
                {community && (
                  <span className="text-muted-foreground font-normal ml-2 text-body">
                    in r/{community}
                  </span>
                )}
              </h1>
            ) : (
              <h1 className="text-heading font-display font-bold text-foreground">
                Search
              </h1>
            )}

            {/* Scoped search badge — shows when community filter is active */}
            {community && q && (
              <div className="mt-3 flex items-center gap-2">
                <Badge variant="secondary" className="text-label">
                  in r/{community}
                </Badge>
                {/* X to clear community filter, keep query */}
                <Link
                  href={`/search?q=${encodeURIComponent(q)}`}
                  className="text-label text-muted-foreground hover:text-foreground transition-colors flex items-center gap-1"
                  aria-label="Clear community filter"
                >
                  <X className="h-3 w-3" />
                  <span>Clear filter</span>
                </Link>
              </div>
            )}

            {q && total > 0 && (
              <p className="text-label text-muted-foreground mt-1">
                {total.toLocaleString()} {total === 1 ? 'result' : 'results'}
              </p>
            )}
          </div>

          {/* Loading skeletons — shown server-side before data (no q provided will skip) */}
          {!q && (
            <div className="flex flex-col gap-[var(--space-md)]">
              {Array.from({ length: 5 }).map((_, i) => (
                <div
                  key={i}
                  className="bg-card border border-border rounded-[var(--radius)] p-[var(--space-md)] space-y-3"
                >
                  <Skeleton className="h-5 w-3/4" />
                  <Skeleton className="h-4 w-full" />
                  <Skeleton className="h-4 w-2/3" />
                </div>
              ))}
            </div>
          )}

          {/* No results empty state */}
          {q && !hasResults && (
            <div className="text-center py-16">
              <p className="text-heading font-display font-bold text-muted-foreground mb-2">
                No results found.
              </p>
              <p className="text-body text-muted-foreground">
                Try broader search terms or explore communities directly.
              </p>
            </div>
          )}

          {/* Results list */}
          {hasResults && (
            <div className="flex flex-col gap-[var(--space-md)]">
              {results.map((post) => (
                <PostCard key={post.id} post={post} />
              ))}
            </div>
          )}

          {/* Pagination */}
          {totalPages > 1 && (
            <nav
              className="mt-8 flex items-center justify-center gap-2"
              aria-label="Search results pagination"
            >
              {pageNum > 1 && (
                <Link
                  href={`/search?q=${encodeURIComponent(q)}${community ? `&community=${encodeURIComponent(community)}` : ''}&page=${pageNum - 1}`}
                  className="px-4 py-2 text-label border border-border rounded-[var(--radius)] hover:bg-muted transition-colors text-foreground"
                >
                  Previous
                </Link>
              )}
              <span className="text-label text-muted-foreground px-2">
                Page {pageNum} of {totalPages}
              </span>
              {pageNum < totalPages && (
                <Link
                  href={`/search?q=${encodeURIComponent(q)}${community ? `&community=${encodeURIComponent(community)}` : ''}&page=${pageNum + 1}`}
                  className="px-4 py-2 text-label border border-border rounded-[var(--radius)] hover:bg-muted transition-colors text-foreground"
                >
                  Next
                </Link>
              )}
            </nav>
          )}
        </div>

        {/* Sidebar: 4 cols */}
        <aside className="lg:col-span-4">
          <Card className="bg-card">
            <CardContent className="p-[var(--space-md)]">
              <h2 className="text-label font-bold text-foreground mb-3 uppercase tracking-wide">
                Search Tips
              </h2>
              <ul className="space-y-2 text-label text-muted-foreground">
                <li>Use specific keywords for better results</li>
                <li>Add &ldquo;in:community&rdquo; to scope to a community</li>
                <li>Browse communities via the Community tab</li>
              </ul>
            </CardContent>
          </Card>
        </aside>
      </div>
    </main>
  )
}
