'use client'

import * as React from 'react'
import { motion, useReducedMotion } from 'framer-motion'
import { feedListVariants, feedItemVariants } from '@/lib/springs'
import { CommentNode } from '@/components/comments/comment-node'

// ── Types ──────────────────────────────────────────────────────────────────────

export type Comment = {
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

type CommentThreadProps = {
  comments: Comment[]
  postId: string
  depth?: number
}

/**
 * CommentThread — recursive comment tree with typographic hierarchy (DESIGN-03).
 *
 * Renders top-level comments with staggered entry animation using Framer Motion.
 * Each comment is a CommentNode which recursively renders its children.
 *
 * Animation: stagger with feedListVariants/feedItemVariants from lib/springs.
 * Accessibility: respects prefers-reduced-motion via useReducedMotion().
 */
export function CommentThread({ comments, postId, depth = 0 }: CommentThreadProps) {
  const prefersReducedMotion = useReducedMotion()

  if (comments.length === 0) {
    return (
      <p className="text-label text-muted-foreground italic py-4">
        No comments yet. Be the first to comment!
      </p>
    )
  }

  // If user prefers reduced motion, skip stagger animation and render immediately
  if (prefersReducedMotion) {
    return (
      <div className="space-y-4">
        {comments.map((comment) => (
          <CommentNode
            key={comment.id}
            comment={comment}
            postId={postId}
            depth={depth}
          />
        ))}
      </div>
    )
  }

  return (
    <motion.div
      className="space-y-4"
      variants={feedListVariants}
      initial="hidden"
      animate="visible"
    >
      {comments.map((comment) => (
        <motion.div key={comment.id} variants={feedItemVariants}>
          <CommentNode
            comment={comment}
            postId={postId}
            depth={depth}
          />
        </motion.div>
      ))}
    </motion.div>
  )
}
