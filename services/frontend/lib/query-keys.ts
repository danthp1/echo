/**
 * TanStack Query key factory.
 * Centralizes all query key arrays so invalidation stays consistent.
 * Pattern: keys.entity.scope(...params)
 */

export const postKeys = {
  all: ['posts'] as const,
  lists: () => [...postKeys.all, 'list'] as const,
  list: (community: string, sort?: string) =>
    [...postKeys.lists(), community, sort] as const,
  details: () => [...postKeys.all, 'detail'] as const,
  detail: (id: string) => [...postKeys.details(), id] as const,
}

export const commentKeys = {
  all: ['comments'] as const,
  lists: () => [...commentKeys.all, 'list'] as const,
  list: (postId: string) => [...commentKeys.lists(), postId] as const,
  details: () => [...commentKeys.all, 'detail'] as const,
  detail: (id: string) => [...commentKeys.details(), id] as const,
}

export const communityKeys = {
  all: ['communities'] as const,
  lists: () => [...communityKeys.all, 'list'] as const,
  list: (sort?: string) => [...communityKeys.lists(), sort] as const,
  details: () => [...communityKeys.all, 'detail'] as const,
  detail: (slug: string) => [...communityKeys.details(), slug] as const,
}

export const userKeys = {
  all: ['users'] as const,
  me: () => [...userKeys.all, 'me'] as const,
  details: () => [...userKeys.all, 'detail'] as const,
  detail: (username: string) => [...userKeys.details(), username] as const,
}

export const voteKeys = {
  all: ['votes'] as const,
  target: (type: 'post' | 'comment', id: string) =>
    [...voteKeys.all, type, id] as const,
}

export const messageKeys = {
  all: ['messages'] as const,
  threads: () => [...messageKeys.all, 'threads'] as const,
  thread: (id: string) => [...messageKeys.threads(), id] as const,
  inbox: () => [...messageKeys.all, 'inbox'] as const,
}

export const searchKeys = {
  all: ['search'] as const,
  results: (query: string, type?: string) =>
    [...searchKeys.all, query, type] as const,
}
