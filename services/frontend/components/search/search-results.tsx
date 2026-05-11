'use client'

import { PostCard } from '@/components/feed/post-card'
import { Skeleton } from '@/components/ui/skeleton'
import { Button } from '@/components/ui/button'
import type { Post } from '@/lib/types'

interface SearchResultsProps {
  results: Post[]
  isLoading?: boolean
  hasMore?: boolean
  onLoadMore?: () => void
}

/**
 * Search results list with skeleton loading states.
 * Renders PostCard for each result, with "Load more" at the bottom if more pages exist.
 */
export function SearchResults({
  results,
  isLoading = false,
  hasMore = false,
  onLoadMore,
}: SearchResultsProps) {
  if (isLoading) {
    return (
      <div className="flex flex-col gap-[var(--space-md)]">
        {Array.from({ length: 5 }).map((_, i) => (
          <SearchResultSkeleton key={i} />
        ))}
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-[var(--space-md)]">
      {results.map((post) => (
        <PostCard key={post.id} post={post} />
      ))}

      {hasMore && (
        <div className="text-center pt-[var(--space-md)]">
          <Button variant="outline" size="sm" onClick={onLoadMore} className="text-label">
            Load more results
          </Button>
        </div>
      )}
    </div>
  )
}

function SearchResultSkeleton() {
  return (
    <div className="bg-card border border-border rounded-[var(--radius)] p-[var(--space-md)] space-y-3">
      <Skeleton className="h-5 w-3/4" />
      <Skeleton className="h-4 w-full" />
      <Skeleton className="h-4 w-2/3" />
      <Skeleton className="h-4 w-1/3" />
    </div>
  )
}
