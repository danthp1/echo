/**
 * Shared type definitions for the frontend.
 * These mirror the backend protobuf/JSON contract.
 */

export type PostType = 'text' | 'link' | 'image'
export type VoteDirection = 'up' | 'down' | null

export interface Post {
  id: string
  title: string
  body?: string
  url?: string
  imageUrl?: string
  type: PostType
  author: string
  authorId?: string
  community: string
  communityId?: string
  score: number
  userVote: VoteDirection
  commentCount: number
  createdAt: string
  updatedAt?: string
  ogTitle?: string
  ogImage?: string
}

export interface Community {
  id: string
  name: string
  slug: string
  description?: string
  memberCount: number
  createdAt: string
  moderators?: Array<{ id: string; username: string }>
  isJoined?: boolean
}

export interface PostsPage {
  posts: Post[]
  cursor?: string
  hasMore: boolean
}

export interface VoteMutationVars {
  targetId: string
  targetType: 'post' | 'comment'
  direction: 'up' | 'down'
}
