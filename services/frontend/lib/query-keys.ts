/**
 * Canonical TanStack Query key definitions for cross-component cache coordination.
 * All components that invalidate or read post/vote/comment queries MUST use these keys.
 */

export const postKeys = {
  all: ['post'] as const,
  detail: (id: string) => ['post', id] as const,
  list: (communityId: string) => ['posts', communityId] as const,
}

export const voteKeys = {
  post: (id: string) => ['vote', 'post', id] as const,
}

export const commentKeys = {
  list: (postId: string) => ['comments', postId] as const,
}

export const communityKeys = {
  all: ['community'] as const,
  detail: (slug: string) => ['community', slug] as const,
  list: () => ['communities'] as const,
}
