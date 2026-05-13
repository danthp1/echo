import Link from 'next/link'
import { Zap, ArrowRight } from 'lucide-react'
import type { Post } from '@/lib/types'

interface TrendingDiscussionCardProps {
  post: Post
}

export function TrendingDiscussionCard({ post }: TrendingDiscussionCardProps) {
  const postUrl = `/r/${post.community}/comments/${post.id}`

  return (
    <article className="bg-[#E6EBFF] border border-[#0033ff] rounded-[var(--radius)] p-6 group cursor-pointer relative overflow-hidden shadow-[0px_10px_30px_rgba(0,51,255,0.04)]">
      {/* Decorative bolt icon */}
      <Zap
        className="absolute top-0 right-0 p-4 text-primary opacity-10 group-hover:opacity-20 transition-opacity"
        style={{ width: '4rem', height: '4rem' }}
        aria-hidden="true"
      />

      {/* Label */}
      <span className="text-label-caps text-primary uppercase tracking-widest">
        Trending Discussion
      </span>

      {/* Title */}
      <Link href={postUrl} className="block mb-3 mt-3">
        <h4 className="text-[24px] font-display font-bold text-foreground leading-[1.4] group-hover:text-primary transition-colors">
          {post.title}
        </h4>
      </Link>

      {/* Avatar stack + participant count */}
      <div className="flex items-center gap-3 mb-4">
        <div className="flex -space-x-2">
          {[0, 1, 2].map((i) => (
            <div key={i} className="w-6 h-6 rounded-full bg-muted border-2 border-[#E6EBFF]" />
          ))}
        </div>
        <span className="text-label-caps text-muted-foreground">
          +{post.commentCount} participating
        </span>
      </div>

      {/* Join Thread link */}
      <Link
        href={postUrl}
        className="text-primary text-label-caps font-medium hover:underline flex items-center gap-1"
      >
        Join Thread
        <ArrowRight className="h-4 w-4" aria-hidden="true" />
      </Link>
    </article>
  )
}
