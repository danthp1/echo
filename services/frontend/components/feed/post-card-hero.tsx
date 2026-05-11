'use client'

import { motion } from 'framer-motion'
import Link from 'next/link'
import Image from 'next/image'
import { MessageSquare, Clock } from 'lucide-react'
import { springs } from '@/lib/springs'
import { VoteStrip } from '@/components/vote/vote-strip'
import { LinkPreviewCard } from '@/components/media/link-preview-card'
import type { Post } from '@/lib/types'
import { formatRelativeTime } from '@/lib/utils'

interface PostCardHeroProps {
  post: Post
}

/**
 * Cover story hero card — DESIGN-04.
 * Full-width, display-size Playfair headline, left accent rule, springs.hero entrance.
 */
export function PostCardHero({ post }: PostCardHeroProps) {
  const postUrl = `/r/${post.community}/comments/${post.id}`
  const deckText =
    post.body
      ? post.body.slice(0, 150) + (post.body.length > 150 ? '…' : '')
      : post.url ?? ''

  return (
    <motion.div
      data-testid="hero-card"
      initial={{ opacity: 0, y: 24 }}
      animate={{ opacity: 1, y: 0 }}
      transition={springs.hero}
      className="relative border-l-4 border-accent bg-card rounded-[var(--radius)] overflow-hidden"
    >
      {/* Full-width image for image posts */}
      {post.type === 'image' && post.imageUrl && (
        <div className="relative w-full aspect-[21/9] overflow-hidden">
          <Image
            src={post.imageUrl}
            alt={post.title}
            fill
            className="object-cover"
            sizes="(max-width: 768px) 100vw, 800px"
          />
        </div>
      )}

      <div className="p-[var(--space-2xl)]">
        {/* Category / community badge */}
        <div className="flex items-center gap-2 mb-3">
          <Link
            href={`/r/${post.community}`}
            className="text-label font-medium text-accent uppercase tracking-wider hover:underline"
            onClick={(e) => e.stopPropagation()}
          >
            r/{post.community}
          </Link>
        </div>

        {/* Display headline */}
        <Link href={postUrl} className="group block">
          <h2 className="text-display font-display font-bold text-foreground group-hover:text-accent transition-colors leading-tight mb-4">
            {post.title}
          </h2>
        </Link>

        {/* Deck */}
        {deckText && (
          <p className="text-body italic text-muted-foreground mb-6 max-w-prose">
            {deckText}
          </p>
        )}

        {/* Link preview for link posts */}
        {post.type === 'link' && post.url && (
          <div className="mb-6">
            <LinkPreviewCard
              url={post.url}
              ogTitle={post.ogTitle}
              ogImage={post.ogImage}
            />
          </div>
        )}

        {/* Byline row */}
        <div className="flex items-center gap-3 text-label text-muted-foreground mb-4">
          <span className="flex items-center gap-1">
            <span className="font-medium text-foreground">u/{post.author}</span>
          </span>
          <span aria-hidden="true">·</span>
          <span className="flex items-center gap-1">
            <Clock className="h-3 w-3" aria-hidden="true" />
            <time dateTime={post.createdAt}>
              {formatRelativeTime(post.createdAt)}
            </time>
          </span>
          <span aria-hidden="true">·</span>
          <Link
            href={`${postUrl}#comments`}
            className="flex items-center gap-1 hover:text-foreground transition-colors"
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
