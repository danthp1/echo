'use client'

import * as React from 'react'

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

type CommentThreadProps = {
  comments: Comment[]
  postId: string
  depth?: number
}

/**
 * CommentThread — stub placeholder.
 * Full implementation in Task 2 of Plan 04.
 */
export function CommentThread({ comments, postId, depth = 0 }: CommentThreadProps) {
  if (comments.length === 0) {
    return (
      <p className="text-label text-muted-foreground italic">
        No comments yet. Be the first to comment!
      </p>
    )
  }

  return (
    <div className="space-y-2">
      {comments.map((comment) => (
        <div key={comment.id} className="text-body text-muted-foreground">
          {comment.author}: {comment.body}
        </div>
      ))}
    </div>
  )
}
