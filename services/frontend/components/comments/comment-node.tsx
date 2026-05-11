'use client'

import * as React from 'react'
import Link from 'next/link'
import { VoteStrip } from '@/components/vote/vote-strip'
import { RemovedPlaceholder } from '@/components/moderation/removed-placeholder'
import { CommentForm } from '@/components/comments/comment-form'
import { cn } from '@/lib/utils'
import type { Comment } from '@/components/comments/comment-thread'

type CommentNodeProps = {
  comment: Comment
  postId: string
  depth: number
}

/**
 * CommentNode — single comment with typographic hierarchy (DESIGN-03).
 *
 * DESIGN-03 indentation rules:
 * - 20px indent per depth level (via Tailwind pl-5 = 20px multiples)
 * - Visual cap at depth 4: Math.min(depth, 4) * 20 px
 * - 1px vertical rule line via border-l border-border — NOT colored borders
 * - "not colored borders" constraint enforced: only border-border used
 *
 * Recursive: renders children as CommentNode with depth + 1.
 */
export function CommentNode({ comment, postId, depth }: CommentNodeProps) {
  const [showReplyForm, setShowReplyForm] = React.useState(false)

  // DESIGN-03: visual indent capped at depth 4; deeper comments share depth-4 style
  const visualDepth = Math.min(depth, 4)

  // Tailwind pl-{n} where n = visualDepth * 5 (Tailwind pl-5 = 20px, pl-10 = 40px, etc.)
  // pl-0 for depth 0 (no indent), pl-5 for depth 1, pl-10 for depth 2, etc.
  const indentClass = visualDepth === 0 ? 'pl-0' : `pl-${visualDepth * 5}`

  // DESIGN-03 rule line: border-l border-border (1px vertical rule, NOT colored)
  const ruleLineClass = depth > 0 ? 'border-l border-border' : ''

  const isEdited =
    comment.updated_at &&
    comment.created_at &&
    comment.updated_at !== comment.created_at

  return (
    <div className={cn('relative', ruleLineClass, indentClass)}>
      {/* Comment content */}
      <div className="py-1">
        {/* Author row */}
        <div className="flex items-center gap-2 mb-1" role="heading" aria-level={Math.min(depth + 1, 6) as 1 | 2 | 3 | 4 | 5 | 6}>
          <Link
            href={`/u/${comment.author}`}
            className="text-label font-bold text-foreground hover:text-accent transition-colors"
          >
            u/{comment.author}
          </Link>
          <time
            className="text-label text-muted-foreground"
            dateTime={comment.created_at}
            title={new Date(comment.created_at).toLocaleString()}
          >
            {formatRelativeTime(comment.created_at)}
          </time>
          {isEdited && (
            <span className="text-label text-muted-foreground italic">
              edited
            </span>
          )}
        </div>

        {/* Comment body or tombstone */}
        {comment.is_removed ? (
          <RemovedPlaceholder type="removed" />
        ) : comment.is_deleted ? (
          <RemovedPlaceholder type="deleted" />
        ) : (
          <p className="text-body text-foreground leading-relaxed mb-2">
            {comment.body}
          </p>
        )}

        {/* Vote strip + reply action */}
        <div className="flex items-center gap-4">
          <VoteStrip
            targetType="comment"
            targetId={comment.id}
            initialScore={comment.score}
            initialVote={comment.user_vote}
            orientation="horizontal"
          />
          <button
            type="button"
            onClick={() => setShowReplyForm((prev) => !prev)}
            className="text-label text-muted-foreground hover:text-foreground transition-colors"
            aria-expanded={showReplyForm}
            aria-label={`Reply to ${comment.author}'s comment`}
          >
            {showReplyForm ? 'Cancel' : 'Reply'}
          </button>
        </div>

        {/* Inline reply form */}
        {showReplyForm && (
          <div className="mt-3">
            <CommentForm
              postId={postId}
              parentCommentId={comment.id}
              onSuccess={() => setShowReplyForm(false)}
              onCancel={() => setShowReplyForm(false)}
            />
          </div>
        )}
      </div>

      {/* Recursive children */}
      {comment.children.length > 0 && (
        <div className="mt-2">
          {comment.children.map((child) => (
            <CommentNode
              key={child.id}
              comment={child}
              postId={postId}
              depth={depth + 1}
            />
          ))}
        </div>
      )}
    </div>
  )
}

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
