'use client'

import * as React from 'react'

type CommentFormProps = {
  postId: string
  parentCommentId?: string
  onSuccess?: () => void
  onCancel?: () => void
}

/**
 * CommentForm — stub placeholder.
 * Full implementation in Task 2 of Plan 04.
 */
export function CommentForm({ postId, parentCommentId, onSuccess, onCancel }: CommentFormProps) {
  return (
    <div className="text-label text-muted-foreground italic">
      Comment form placeholder — full implementation in Task 2.
    </div>
  )
}
