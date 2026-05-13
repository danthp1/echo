'use client'

import { motion } from 'framer-motion'
import Link from 'next/link'
import Image from 'next/image'
import { MessageSquare } from 'lucide-react'
import { springs } from '@/lib/springs'
import { VoteStrip } from '@/components/vote/vote-strip'
import { LinkPreviewCard } from '@/components/media/link-preview-card'
import type { Post } from '@/lib/types'
import { formatRelativeTime } from '@/lib/utils'
import { cn } from '@/lib/utils'

interface PostCardProps {
  post: Post
  className?: string
}

/**
 * Standard feed card — headline, deck, byline, vote strip (DESIGN-02).
 * Hover lift using springs.hover.
 */
export function PostCard({ post, className }: PostCardProps) {
  const postUrl = `/r/${post.community}/comments/${post.id}`
  const deckText = post.body
    ? post.body.slice(0, 100) + (post.body.length > 100 ? '…' : '')
    : undefined

  return (
    <motion.div
      data-testid="feed-card"
      whileHover={{ y: -2 }}
      transition={springs.hover}
      className={cn(
        'bg-card border border-border rounded-[var(--radius)] overflow-hidden',
        'hover:shadow-sm transition-shadow',
        className
      )}
    >
      {/* Thumbnail for image posts */}
      {post.type === 'image' && post.imageUrl && (
        <div className="relative w-full aspect-video overflow-hidden">
          <Image
            src={post.imageUrl}
            alt={post.title}
            fill
            className="object-cover"
            sizes="(max-width: 768px) 100vw, 380px"
          />
        </div>
      )}

      <div className="p-[var(--space-md)]">
        {/* Category label — UI-FEED-04 */}
        <p className="text-label-caps text-muted-foreground uppercase mb-1">
          r/{post.community}
        </p>

        {/* Headline */}
        <Link href={postUrl} className="group block mb-2">
          <h3 className="text-heading font-display font-bold text-foreground group-hover:text-accent transition-colors leading-tight">
            {post.title}
          </h3>
        </Link>

        {/* Deck */}
        {deckText && (
          <p className="text-label text-muted-foreground mb-3 line-clamp-2">
            {deckText}
          </p>
        )}

        {/* Link preview for link posts */}
        {post.type === 'link' && post.url && (
          <div className="mb-3">
            <LinkPreviewCard
              url={post.url}
              ogTitle={post.ogTitle}
              ogImage={post.ogImage}
            />
          </div>
        )}

        {/* Byline */}
        <div className="flex items-center gap-2 text-label text-muted-foreground mb-3 flex-wrap">
          <span className="font-medium text-foreground">u/{post.author}</span>
          <span aria-hidden="true">·</span>
          <time dateTime={post.createdAt}>{formatRelativeTime(post.createdAt)}</time>
          <span aria-hidden="true">·</span>
          <Link
            href={`${postUrl}#comments`}
            className="flex items-center gap-1 hover:text-foreground transition-colors"
            onClick={(e) => e.stopPropagation()}
          >
            <MessageSquare className="h-3 w-3" aria-hidden="true" />
            <span>{post.commentCount} comments</span>
          </Link>
        </div>

        {/* Vote strip */}
        <VoteStrip
          targetId={post.id}
          targetType="post"
          initialScore={post.score}
          initialVote={post.userVote}
        />
      </div>
    </motion.div>
  )
}
