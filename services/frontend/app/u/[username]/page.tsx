import type { Metadata } from 'next'
import { notFound } from 'next/navigation'
import { BACKEND_URL } from '@/lib/api'
import { ProfileHeader } from '@/components/profile/profile-header'
import { PostCard } from '@/components/feed/post-card'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { formatRelativeTime } from '@/lib/utils'
import type { Post } from '@/lib/types'

interface UserProfilePageProps {
  params: Promise<{ username: string }>
  searchParams: Promise<{ tab?: string; cursor?: string }>
}

interface UserProfile {
  id: string
  username: string
  displayName?: string
  createdAt: string
  postKarma: number
  commentKarma: number
}

interface UserComment {
  id: string
  body: string
  postId: string
  postTitle: string
  community: string
  createdAt: string
  score: number
}

interface UserPostsPage {
  posts: Post[]
  cursor?: string
  hasMore: boolean
}

interface UserCommentsPage {
  comments: UserComment[]
  cursor?: string
  hasMore: boolean
}

export async function generateMetadata({
  params,
}: UserProfilePageProps): Promise<Metadata> {
  const { username } = await params
  return {
    title: `u/${username} — The Daily Discourse`,
  }
}

export default async function UserProfilePage({
  params,
  searchParams,
}: UserProfilePageProps) {
  const { username } = await params
  const { tab = 'posts', cursor } = await searchParams

  // Fetch user profile (public route — no auth needed)
  // .catch(() => null) handles both non-OK responses and network errors (e.g. backend unreachable)
  const user = await fetch(
    `${BACKEND_URL}/api/users/${username}`,
    { cache: 'no-store' }
  ).then((res) => {
    if (!res.ok) return null
    return res.json() as Promise<UserProfile>
  }).catch(() => null)

  if (!user) {
    notFound()
  }

  // Fetch posts and comments in parallel
  const [postsData, commentsData] = await Promise.all([
    fetch(
      `${BACKEND_URL}/api/users/${username}/posts${cursor ? `?cursor=${cursor}` : ''}`,
      { cache: 'no-store' }
    )
      .then((res) => (res.ok ? (res.json() as Promise<UserPostsPage>) : null))
      .catch(() => null),
    fetch(
      `${BACKEND_URL}/api/users/${username}/comments${cursor ? `?cursor=${cursor}` : ''}`,
      { cache: 'no-store' }
    )
      .then((res) => (res.ok ? (res.json() as Promise<UserCommentsPage>) : null))
      .catch(() => null),
  ])

  const posts = postsData?.posts ?? []
  const comments = commentsData?.comments ?? []
  const totalKarma = (user.postKarma ?? 0) + (user.commentKarma ?? 0)

  return (
    <main className="min-h-screen bg-background py-[var(--space-xl)]">
      <div
        className="grid grid-cols-1 lg:grid-cols-12 gap-[var(--space-xl)] max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)] lg:px-[var(--space-xl)]"
      >
        {/* Main content: 8 cols */}
        <div className="lg:col-span-8">
          <ProfileHeader
            username={user.username}
            createdAt={user.createdAt}
            displayName={user.displayName}
          />

          {/* Posts / Comments Tabs */}
          <Tabs defaultValue={tab}>
            <TabsList className="mb-6">
              <TabsTrigger value="posts">Posts</TabsTrigger>
              <TabsTrigger value="comments">Comments</TabsTrigger>
            </TabsList>

            {/* Posts tab */}
            <TabsContent value="posts">
              {posts.length === 0 ? (
                <div className="text-center py-16">
                  <p className="text-heading font-display font-bold text-muted-foreground mb-2">
                    No posts yet.
                  </p>
                  <p className="text-body text-muted-foreground">
                    Posts u/{username} creates will appear here.
                  </p>
                </div>
              ) : (
                <div className="flex flex-col gap-[var(--space-md)]">
                  {posts.map((post) => (
                    <PostCard key={post.id} post={post} />
                  ))}
                  {postsData?.hasMore && (
                    <div className="text-center pt-[var(--space-md)]">
                      <a
                        href={`/u/${username}?tab=posts&cursor=${postsData.cursor}`}
                        className="inline-block px-6 py-2 text-label font-medium border border-border rounded-[var(--radius)] hover:bg-muted transition-colors text-foreground"
                      >
                        Load more posts
                      </a>
                    </div>
                  )}
                </div>
              )}
            </TabsContent>

            {/* Comments tab */}
            <TabsContent value="comments">
              {comments.length === 0 ? (
                <div className="text-center py-16">
                  <p className="text-heading font-display font-bold text-muted-foreground mb-2">
                    No comments yet.
                  </p>
                  <p className="text-body text-muted-foreground">
                    Comments u/{username} leaves will appear here.
                  </p>
                </div>
              ) : (
                <div className="flex flex-col gap-[var(--space-md)]">
                  {comments.map((comment) => (
                    <Card
                      key={comment.id}
                      className="overflow-hidden"
                    >
                      <CardContent className="p-[var(--space-md)]">
                        {/* Post context */}
                        <div className="text-label text-muted-foreground mb-3">
                          <a
                            href={`/r/${comment.community}/comments/${comment.postId}`}
                            className="hover:text-accent transition-colors font-medium text-foreground"
                          >
                            {comment.postTitle}
                          </a>
                          <span className="mx-1">·</span>
                          <a
                            href={`/r/${comment.community}`}
                            className="hover:text-accent transition-colors"
                          >
                            r/{comment.community}
                          </a>
                          <span className="mx-1">·</span>
                          <time dateTime={comment.createdAt}>
                            {formatRelativeTime(comment.createdAt)}
                          </time>
                        </div>

                        {/* Comment body snippet */}
                        <p className="text-body text-foreground line-clamp-3">
                          {comment.body}
                        </p>

                        {/* Score */}
                        <p className="text-label text-muted-foreground mt-2">
                          {comment.score} {comment.score === 1 ? 'point' : 'points'}
                        </p>
                      </CardContent>
                    </Card>
                  ))}
                  {commentsData?.hasMore && (
                    <div className="text-center pt-[var(--space-md)]">
                      <a
                        href={`/u/${username}?tab=comments&cursor=${commentsData.cursor}`}
                        className="inline-block px-6 py-2 text-label font-medium border border-border rounded-[var(--radius)] hover:bg-muted transition-colors text-foreground"
                      >
                        Load more comments
                      </a>
                    </div>
                  )}
                </div>
              )}
            </TabsContent>
          </Tabs>
        </div>

        {/* Sidebar: 4 cols — karma stats card */}
        <aside className="lg:col-span-4">
          <Card className="bg-card">
            <CardHeader className="pb-3">
              <CardTitle className="text-heading font-display font-bold">
                u/{username}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              {/* Post Karma — magazine pull-stat style */}
              <div>
                <p className="text-heading font-display font-bold text-foreground leading-none">
                  {(user.postKarma ?? 0).toLocaleString()}
                </p>
                <p className="text-label text-muted-foreground mt-1">Post Karma</p>
              </div>

              <Separator />

              {/* Comment Karma */}
              <div>
                <p className="text-heading font-display font-bold text-foreground leading-none">
                  {(user.commentKarma ?? 0).toLocaleString()}
                </p>
                <p className="text-label text-muted-foreground mt-1">Comment Karma</p>
              </div>

              <Separator />

              {/* Total karma */}
              <div>
                <p className="text-heading font-display font-bold text-foreground leading-none">
                  {totalKarma.toLocaleString()}
                </p>
                <p className="text-label text-muted-foreground mt-1">Total Karma</p>
              </div>

              <Separator />

              {/* Member since */}
              <div>
                <p className="text-label text-muted-foreground">
                  Member since {formatRelativeTime(user.createdAt)}
                </p>
              </div>
            </CardContent>
          </Card>
        </aside>
      </div>
    </main>
  )
}
