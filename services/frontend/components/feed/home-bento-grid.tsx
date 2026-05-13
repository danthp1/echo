'use client'

import { motion } from 'framer-motion'
import Link from 'next/link'
import { ArrowUpRight } from 'lucide-react'
import { feedListVariants, feedItemVariants } from '@/lib/springs'
import { HomeHeroCard } from '@/components/feed/home-hero-card'
import { TrendingDiscussionCard } from '@/components/feed/trending-discussion-card'
import type { Post } from '@/lib/types'

interface HomeBentoGridProps {
  posts: Post[]
}

export function HomeBentoGrid({ posts }: HomeBentoGridProps) {
  if (posts.length === 0) {
    return (
      <div className="py-[var(--space-3xl)] text-center">
        <p className="text-headline font-display font-bold text-muted-foreground mb-2">
          Nothing yet.
        </p>
        <p className="text-body text-muted-foreground">
          Be the first to post in any community.
        </p>
      </div>
    )
  }

  const heroPost = posts[0]
  const trendingPost = posts.length > 1 ? posts[1] : undefined
  const secondaryPost = posts.length > 2 ? posts[2] : undefined
  const curatedPosts = posts.slice(3, 5)

  return (
    <motion.div variants={feedListVariants} initial="hidden" animate="visible">
      {/* Hero + Sidebar bento grid */}
      <div className="grid grid-cols-1 md:grid-cols-12 gap-[var(--space-lg)]">
        {/* Hero card — col-span-8 */}
        <motion.div variants={feedItemVariants} className="md:col-span-8">
          <HomeHeroCard post={heroPost} />
        </motion.div>

        {/* Sidebar — col-span-4 */}
        <div className="md:col-span-4 flex flex-col gap-[var(--space-lg)]">
          {trendingPost && (
            <motion.div variants={feedItemVariants}>
              <TrendingDiscussionCard post={trendingPost} />
            </motion.div>
          )}

          {/* Secondary thread card — inline JSX */}
          {secondaryPost && (
            <motion.div variants={feedItemVariants}>
              <SecondaryThreadCard post={secondaryPost} />
            </motion.div>
          )}
        </div>
      </div>

      {/* Hairline divider */}
      {curatedPosts.length > 0 && (
        <hr className="border-border my-8 col-span-full" />
      )}

      {/* Curated Signals section */}
      {curatedPosts.length > 0 && (
        <div>
          <h3 className="text-headline font-display text-foreground mb-[var(--space-lg)]">
            Curated Signals
          </h3>
          <motion.div
            variants={feedListVariants}
            initial="hidden"
            animate="visible"
            className="grid grid-cols-1 md:grid-cols-3 gap-[var(--space-lg)]"
          >
            {curatedPosts.map((post) => (
              <motion.div key={post.id} variants={feedItemVariants}>
                <CuratedCard post={post} />
              </motion.div>
            ))}
          </motion.div>
        </div>
      )}
    </motion.div>
  )
}

/* ─── Secondary Thread Card (inline) ─────────────────────────────────── */

function SecondaryThreadCard({ post }: { post: Post }) {
  const postUrl = `/r/${post.community}/comments/${post.id}`
  const categoryLabel = post.community.replace(/^r\//, '').replace(/^\w/, c => c.toUpperCase())
  const excerpt = post.body?.slice(0, 100)

  return (
    <Link href={postUrl} className="block">
      <article className="bg-card border border-border rounded-[var(--radius)] p-6 flex-1 flex flex-col justify-between group cursor-pointer shadow-[0px_10px_30px_rgba(0,51,255,0.04)]">
        <div>
          <span className="text-label-caps text-muted-foreground uppercase">
            {categoryLabel}
          </span>
          <h4 className="text-[24px] font-display font-bold text-foreground leading-[1.4] mb-3 mt-2 group-hover:text-primary transition-colors">
            {post.title}
          </h4>
          {excerpt && (
            <p className="text-body text-muted-foreground line-clamp-2">
              {excerpt}
            </p>
          )}
        </div>
        <div className="flex items-center justify-between mt-4">
          <span className="text-label-caps text-muted-foreground">By {post.author}</span>
          <ArrowUpRight className="h-4 w-4 text-muted-foreground group-hover:text-primary transition-colors" />
        </div>
      </article>
    </Link>
  )
}

/* ─── Curated Card ────────────────────────────────────────────────────── */

function CuratedCard({ post }: { post: Post }) {
  const postUrl = `/r/${post.community}/comments/${post.id}`
  const categoryLabel = post.community.replace(/^r\//, '').replace(/^\w/, c => c.toUpperCase())
  const excerpt = post.body?.slice(0, 120)

  return (
    <Link href={postUrl} className="block h-full">
      <article className="bg-card border border-border rounded-[var(--radius)] overflow-hidden group cursor-pointer flex flex-col h-full shadow-[0px_10px_30px_rgba(0,51,255,0.04)]">
        {/* Image or placeholder */}
        <div className="h-48 w-full relative overflow-hidden bg-muted">
          {post.imageUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={post.imageUrl}
              alt={post.title}
              className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
            />
          ) : (
            <div className="h-48 w-full bg-muted flex items-center justify-center">
              <span className="text-display font-display text-muted-foreground/30">
                {post.community[0]?.toUpperCase()}
              </span>
            </div>
          )}
        </div>

        {/* Content */}
        <div className="p-6 flex-1 flex flex-col">
          <span className="text-label-caps text-muted-foreground uppercase mb-2">
            {categoryLabel}
          </span>
          <h4 className="text-[20px] font-display font-bold text-foreground mb-2 group-hover:text-primary transition-colors line-clamp-2">
            {post.title}
          </h4>
          {excerpt && (
            <p className="text-body text-muted-foreground text-[15px] line-clamp-2 mt-auto">
              {excerpt}
            </p>
          )}
        </div>
      </article>
    </Link>
  )
}
