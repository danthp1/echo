'use client'

import { useState } from 'react'
import { motion } from 'framer-motion'
import { feedListVariants, feedItemVariants } from '@/lib/springs'
import { PostCardHero } from '@/components/feed/post-card-hero'
import { PostCard } from '@/components/feed/post-card'
import type { Post } from '@/lib/types'
import { apiFetch } from '@/lib/api'

interface FeedListProps {
  posts: Post[]
  hasMore: boolean
  cursor?: string | null
  community: string
  sort: string
  emptyHeading?: string
  emptyBody?: string
}

/**
 * Feed layout — hero for first post, 2-column editorial grid for the rest.
 * Stagger animations with feedListVariants/feedItemVariants.
 */
export function FeedList({
  posts: initialPosts,
  hasMore: initialHasMore,
  cursor: initialCursor,
  community,
  sort,
  emptyHeading = 'Nothing here yet.',
  emptyBody = 'Be the first to post in this community.',
}: FeedListProps) {
  const [posts, setPosts] = useState<Post[]>(initialPosts)
  const [hasMore, setHasMore] = useState(initialHasMore)
  const [cursor, setCursor] = useState<string | null | undefined>(initialCursor)
  const [loading, setLoading] = useState(false)

  const loadMore = async () => {
    if (loading || !hasMore) return
    setLoading(true)
    try {
      const params = new URLSearchParams({ community, sort })
      if (cursor) params.set('cursor', cursor)
      const data = await apiFetch<{ posts: Post[]; cursor?: string; hasMore: boolean }>(
        `/posts?${params.toString()}`
      )
      setPosts((prev) => [...prev, ...data.posts])
      setHasMore(data.hasMore)
      setCursor(data.cursor)
    } catch {
      // silently fail — user can retry
    } finally {
      setLoading(false)
    }
  }

  if (posts.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-[var(--space-3xl)] text-center">
        <p className="text-heading font-display font-bold text-muted-foreground mb-2">
          {emptyHeading}
        </p>
        <p className="text-body text-muted-foreground">
          {emptyBody}
        </p>
      </div>
    )
  }

  const [heroPost, ...gridPosts] = posts

  return (
    <motion.div
      variants={feedListVariants}
      initial="hidden"
      animate="visible"
      className="space-y-[var(--space-2xl)]"
    >
      {/* Hero card — first post gets cover story treatment */}
      <motion.div variants={feedItemVariants}>
        <PostCardHero post={heroPost} />
      </motion.div>

      {/* 2-column editorial grid for remaining posts */}
      {gridPosts.length > 0 && (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-[var(--space-lg)] mt-[var(--space-2xl)]">
          {gridPosts.map((post) => (
            <motion.div key={post.id} variants={feedItemVariants}>
              <PostCard post={post} className="h-full" />
            </motion.div>
          ))}
        </div>
      )}

      {/* Load more */}
      {hasMore && (
        <div className="flex justify-center pt-[var(--space-lg)]">
          <button
            onClick={loadMore}
            disabled={loading}
            className="px-6 py-2 border border-border rounded-[var(--radius)] text-label font-medium hover:bg-muted disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {loading ? 'Loading…' : 'Load more posts'}
          </button>
        </div>
      )}
    </motion.div>
  )
}
