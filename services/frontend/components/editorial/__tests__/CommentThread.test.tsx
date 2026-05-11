import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import React from 'react'
import { CommentNode } from '@/components/comments/comment-node'
import type { Comment } from '@/components/comments/comment-thread'

// ── Test helpers ──────────────────────────────────────────────────────────────

function createQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  })
}

function createComment(overrides: Partial<Comment> = {}): Comment {
  return {
    id: 'test-comment-1',
    author: 'testuser',
    body: 'This is a test comment',
    score: 10,
    user_vote: 0,
    children: [],
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
    is_removed: false,
    is_deleted: false,
    depth: 0,
    ...overrides,
  }
}

function renderCommentNode(comment: Comment, depth: number) {
  const queryClient = createQueryClient()
  const { container } = render(
    <QueryClientProvider client={queryClient}>
      <CommentNode
        comment={comment}
        postId="test-post-id"
        depth={depth}
      />
    </QueryClientProvider>
  )
  return container
}

// ── Tests ─────────────────────────────────────────────────────────────────────

describe('DESIGN-03: Comment Thread Typographic Hierarchy', () => {
  it('should indent comments by 20px per depth level', () => {
    // depth 0 → pl-0 (no indent)
    const depth0Container = renderCommentNode(createComment({ depth: 0 }), 0)
    const depth0Root = depth0Container.firstElementChild as HTMLElement
    expect(depth0Root.className).toContain('pl-0')

    // depth 1 → pl-5 (Tailwind pl-5 = 20px indent)
    const depth1Container = renderCommentNode(createComment({ depth: 1 }), 1)
    const depth1Root = depth1Container.firstElementChild as HTMLElement
    expect(depth1Root.className).toContain('pl-5')
  })

  it('should cap visual indentation at depth 4', () => {
    // depth 5 → visual depth capped at 4 → pl-20 (same as depth 4)
    const depth5Container = renderCommentNode(createComment({ depth: 5 }), 5)
    const depth5Root = depth5Container.firstElementChild as HTMLElement
    expect(depth5Root.className).toContain('pl-20')

    // depth 8 → also capped at pl-20
    const depth8Container = renderCommentNode(createComment({ depth: 8 }), 8)
    const depth8Root = depth8Container.firstElementChild as HTMLElement
    expect(depth8Root.className).toContain('pl-20')

    // depth 4 → pl-20 (the visual cap, not capped in data)
    const depth4Container = renderCommentNode(createComment({ depth: 4 }), 4)
    const depth4Root = depth4Container.firstElementChild as HTMLElement
    expect(depth4Root.className).toContain('pl-20')
  })

  it('should use border-l rule lines, not colored borders', () => {
    // Depth > 0 should have border-l border-border (1px rule line)
    const container = renderCommentNode(createComment({ depth: 1 }), 1)
    const root = container.firstElementChild as HTMLElement
    // Rule line: border-l border-border (NOT blue/red/etc.)
    expect(root.className).toContain('border-l')
    expect(root.className).toContain('border-border')
    // Ensure no colored border classes
    expect(root.className).not.toMatch(/border-blue|border-red|border-green|border-accent/)
  })
})
