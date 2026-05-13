import Link from 'next/link'
import { Bookmark } from 'lucide-react'
import type { Post } from '@/lib/types'

interface HomeHeroCardProps {
  post: Post
}

export function HomeHeroCard({ post }: HomeHeroCardProps) {
  const postUrl = `/r/${post.community}/comments/${post.id}`
  const categoryLabel = post.community.replace(/^r\//, '').replace(/^\w/, c => c.toUpperCase())
  const wordCount = post.body ? post.body.split(/\s+/).length : 0
  const readTime = wordCount > 0 ? Math.ceil(wordCount / 200) : 2
  const excerpt = post.body?.slice(0, 200)

  return (
    <article className="bg-card border border-border rounded-[var(--radius)] overflow-hidden flex flex-col group cursor-pointer shadow-[0px_10px_30px_rgba(0,51,255,0.04)]">
      {/* Image section — plain <img> not Next.js <Image> (imageUrl may be non-MinIO OGP URL) */}
      <div className="relative h-64 md:h-80 w-full overflow-hidden bg-muted">
        {post.imageUrl ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={post.imageUrl}
            alt={post.title}
            className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
          />
        ) : (
          <div className="h-64 md:h-80 w-full bg-muted" aria-hidden="true" />
        )}
      </div>

      {/* Content area */}
      <div className="bg-card p-8 flex flex-col flex-1">
        {/* Category pill + read-time */}
        <div className="flex items-center gap-3 mb-4">
          <span className="bg-primary text-primary-foreground text-label-caps uppercase px-3 py-1 rounded-full">
            {categoryLabel}
          </span>
          <span className="text-label-caps text-muted-foreground">{readTime} min read</span>
        </div>

        {/* Title */}
        <Link href={postUrl} className="block mb-4">
          <h3 className="text-[32px] font-display font-bold text-foreground leading-[1.3] group-hover:text-primary transition-colors">
            {post.title}
          </h3>
        </Link>

        {/* Excerpt */}
        {excerpt && (
          <p className="text-body text-muted-foreground mb-6 flex-1 line-clamp-3">
            {excerpt}
          </p>
        )}

        {/* Bottom row: author + bookmark */}
        <div className="flex items-center justify-between border-t border-border pt-4">
          <div className="flex items-center gap-2">
            <div className="w-8 h-8 rounded-full bg-muted flex items-center justify-center">
              <span className="text-label-caps font-medium text-muted-foreground">
                {post.author[0]?.toUpperCase()}
              </span>
            </div>
            <span className="text-label-caps font-medium text-foreground">u/{post.author}</span>
          </div>
          <button aria-label="Bookmark post" className="hover:text-primary transition-colors">
            <Bookmark className="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
      </div>
    </article>
  )
}
