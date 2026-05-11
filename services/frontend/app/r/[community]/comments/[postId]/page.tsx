import * as React from 'react'
import type { Metadata } from 'next'
import Link from 'next/link'
import Image from 'next/image'
import { notFound } from 'next/navigation'
import { PostBody } from '@/components/post/post-body'
import { RemovedPlaceholder } from '@/components/moderation/removed-placeholder'
import { VoteStrip } from '@/components/vote/vote-strip'
import { EditorialRule } from '@/components/ui/editorial-rule'
import { CommentThread } from '@/components/comments/comment-thread'
import { CommentForm } from '@/components/comments/comment-form'
import { Separator } from '@/components/ui/separator'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { serverFetch, BACKEND_URL } from '@/lib/api'
import { getSessionToken } from '@/lib/auth'
import { postKeys } from '@/lib/query-keys'

// ── Types ──────────────────────────────────────────────────────────────────────

type Post = {
  id: string
  title: string
  body?: string
  url?: string
  image_url?: string
  type: 'text' | 'link' | 'image'
  author: string
  community: string
  score: number
  user_vote?: 1 | -1 | 0 | null
  comment_count: number
  created_at: string
  updated_at: string
  is_removed?: boolean
  is_deleted?: boolean
}

type Comment = {
  id: string
  author: string
  body: string
  score: number
  user_vote?: 1 | -1 | 0 | null
  children: Comment[]
  created_at: string
  updated_at: string
  is_removed?: boolean
  is_deleted?: boolean
  depth: number
}

type PageProps = {
  params: Promise<{ community: string; postId: string }>
  searchParams: Promise<{ sort?: string }>
}

// ── Metadata ──────────────────────────────────────────────────────────────────

export async function generateMetadata({ params }: PageProps): Promise<Metadata> {
  const { community, postId } = await params
  const token = await getSessionToken()
  const post = await serverFetch<Post>(
    `/api/posts/${postId}`,
    token,
    { next: { revalidate: 60 } }
  ).catch(() => null)

  if (!post) {
    return { title: `Post — r/${community}` }
  }

  return {
    title: `${post.title} — r/${community}`,
    description: post.body?.slice(0, 160),
  }
}

// ── Page ──────────────────────────────────────────────────────────────────────

export default async function PostDetailPage({ params, searchParams }: PageProps) {
  const { community, postId } = await params
  const { sort = 'best' } = await searchParams
  const token = await getSessionToken()

  // Fetch post and comments in parallel
  const [post, comments] = await Promise.allSettled([
    serverFetch<Post>(`/api/posts/${postId}`, token),
    serverFetch<Comment[]>(
      `/api/comments?post_id=${postId}&sort=${sort}`,
      token
    ),
  ])

  const postData = post.status === 'fulfilled' ? post.value : null
  const commentsData =
    comments.status === 'fulfilled' ? (comments.value ?? []) : []

  if (!postData) {
    notFound()
  }

  const isEdited =
    postData.updated_at &&
    postData.created_at &&
    postData.updated_at !== postData.created_at

  const titleTruncated =
    postData.title.length > 60
      ? postData.title.slice(0, 57) + '...'
      : postData.title

  // Query key for VoteStrip invalidation
  const _postQueryKey = postKeys.detail(postId)

  return (
    <main
      className="mx-auto px-4 py-8"
      style={{ maxWidth: 'var(--page-max-width)' }}
    >
      <div className="flex gap-8">
        {/* ── Main content column ─────────────────────────────────────── */}
        <article
          className="flex-1 min-w-0"
          style={{ maxWidth: 'var(--content-width)' }}
        >
          {/* Breadcrumb */}
          <nav
            aria-label="Breadcrumb"
            className="flex items-center gap-1.5 text-label text-muted-foreground mb-4"
          >
            <Link
              href={`/r/${community}`}
              className="hover:text-accent transition-colors"
            >
              r/{community}
            </Link>
            <span aria-hidden="true">&rsaquo;</span>
            <span className="text-foreground" title={postData.title}>
              {titleTruncated}
            </span>
          </nav>

          {/* Post title */}
          <h1 className="text-heading font-display font-bold text-foreground mb-3 leading-snug">
            {postData.title}
          </h1>

          {/* Byline row */}
          <div className="flex items-center gap-2 text-label text-muted-foreground mb-4 flex-wrap">
            <Link
              href={`/u/${postData.author}`}
              className="hover:text-accent transition-colors"
            >
              u/{postData.author}
            </Link>
            <span aria-hidden="true">&middot;</span>
            <Link
              href={`/r/${community}`}
              className="hover:text-accent transition-colors"
            >
              r/{community}
            </Link>
            <span aria-hidden="true">&middot;</span>
            <time
              dateTime={postData.created_at}
              title={new Date(postData.created_at).toLocaleString()}
            >
              {formatRelativeTime(postData.created_at)}
            </time>
            {isEdited && (
              <>
                <span aria-hidden="true">&middot;</span>
                <span className="italic">edited</span>
              </>
            )}
          </div>

          {/* Post content */}
          {postData.is_removed ? (
            <RemovedPlaceholder type="removed" />
          ) : postData.is_deleted ? (
            <RemovedPlaceholder type="deleted" />
          ) : (
            <>
              {/* Image post */}
              {postData.type === 'image' && postData.image_url && (
                <div className="mb-4 rounded-sm overflow-hidden">
                  <Image
                    src={postData.image_url}
                    alt={postData.title}
                    width={752}
                    height={400}
                    className="w-full h-auto object-cover"
                    priority
                  />
                </div>
              )}

              {/* Link post */}
              {postData.type === 'link' && postData.url && (
                <div className="mb-4">
                  <a
                    href={postData.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-accent underline text-body flex items-center gap-1 hover:no-underline"
                  >
                    {postData.url}
                    <span className="text-label" aria-label="opens in new tab">
                      &#8599;
                    </span>
                  </a>
                </div>
              )}

              {/* Text post body */}
              {postData.body && <PostBody content={postData.body} />}
            </>
          )}

          {/* VoteStrip below post body */}
          <div className="mt-4 mb-2">
            <VoteStrip
              targetType="post"
              targetId={postData.id}
              initialScore={postData.score}
              initialVote={postData.user_vote}
              orientation="horizontal"
            />
          </div>

          {/* Post actions row */}
          <div className="flex items-center gap-4 text-label text-muted-foreground mb-6">
            <span>{postData.comment_count} comments</span>
            <button
              className="hover:text-foreground transition-colors"
              onClick={undefined}
              type="button"
            >
              Share
            </button>
            <button
              className="hover:text-foreground transition-colors"
              type="button"
            >
              Report
            </button>
          </div>

          <Separator className="mb-6" />

          {/* EditorialRule for Comments section */}
          <EditorialRule label="Comments" />

          {/* Comment sort tabs */}
          <div className="mb-6">
            <Tabs defaultValue={sort}>
              <TabsList className="text-label">
                {(['best', 'new', 'top', 'controversial'] as const).map(
                  (sortOption) => (
                    <TabsTrigger key={sortOption} value={sortOption} asChild>
                      <Link
                        href={`/r/${community}/comments/${postId}?sort=${sortOption}`}
                        className="capitalize"
                      >
                        {sortOption}
                      </Link>
                    </TabsTrigger>
                  )
                )}
              </TabsList>
            </Tabs>
          </div>

          {/* Comment submission form */}
          <div className="mb-8">
            <CommentForm postId={postId} />
          </div>

          {/* Comment thread */}
          <CommentThread
            comments={commentsData}
            postId={postId}
          />
        </article>

        {/* ── Sidebar (desktop only) ────────────────────────────────── */}
        <aside
          className="hidden lg:block flex-shrink-0"
          style={{ width: 'var(--sidebar-width)' }}
        >
          <div className="sticky top-20">
            <div className="bg-card border border-border rounded-sm p-4">
              <h2 className="text-label font-bold text-foreground mb-2 uppercase tracking-wide">
                About r/{community}
              </h2>
              <p className="text-label text-muted-foreground">
                Community sidebar will be loaded in a future update.
              </p>
            </div>
          </div>
        </aside>
      </div>
    </main>
  )
}

// ── Helpers ───────────────────────────────────────────────────────────────────

function formatRelativeTime(dateString: string): string {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffSeconds = Math.floor(diffMs / 1000)
  const diffMinutes = Math.floor(diffSeconds / 60)
  const diffHours = Math.floor(diffMinutes / 60)
  const diffDays = Math.floor(diffHours / 24)

  if (diffDays > 365) return `${Math.floor(diffDays / 365)} years ago`
  if (diffDays > 30) return `${Math.floor(diffDays / 30)} months ago`
  if (diffDays > 0) return `${diffDays} day${diffDays === 1 ? '' : 's'} ago`
  if (diffHours > 0) return `${diffHours} hour${diffHours === 1 ? '' : 's'} ago`
  if (diffMinutes > 0)
    return `${diffMinutes} minute${diffMinutes === 1 ? '' : 's'} ago`
  return 'just now'
}
