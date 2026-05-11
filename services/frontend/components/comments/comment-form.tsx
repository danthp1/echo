'use client'

import * as React from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { motion } from 'framer-motion'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { springs } from '@/lib/springs'
import { apiPost } from '@/lib/api'
import { commentKeys } from '@/lib/query-keys'

// ── Schema ─────────────────────────────────────────────────────────────────────

const commentSchema = z.object({
  body: z.string().min(1, 'Comment cannot be empty').max(10000, 'Comment is too long'),
})

type CommentFormValues = z.infer<typeof commentSchema>

// ── Types ──────────────────────────────────────────────────────────────────────

type CommentFormProps = {
  postId: string
  parentCommentId?: string
  onSuccess?: () => void
  onCancel?: () => void
}

type CommentResponse = {
  id: string
  body: string
  author: string
  created_at: string
}

/**
 * CommentForm — authenticated comment submission form.
 *
 * - Submits via BFF proxy: POST /api/comments (through [...proxy]/route.ts)
 * - Bearer token injected server-side from HttpOnly cookie (T-09-02/T-09-03 mitigations)
 * - On success: invalidates commentKeys.list(postId) via TanStack Query
 * - On error: shows toast-style error message
 * - Cancel button collapses the form (for reply use case)
 * - Animated entrance with springs.modal
 */
export function CommentForm({
  postId,
  parentCommentId,
  onSuccess,
  onCancel,
}: CommentFormProps) {
  const queryClient = useQueryClient()
  const [submitError, setSubmitError] = React.useState<string | null>(null)

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<CommentFormValues>({
    resolver: zodResolver(commentSchema),
  })

  const commentMutation = useMutation({
    mutationFn: (data: CommentFormValues) =>
      apiPost<CommentResponse>('/comments', {
        post_id: postId,
        parent_comment_id: parentCommentId ?? null,
        body: data.body,
      }),
    onSuccess: () => {
      reset()
      setSubmitError(null)
      // Invalidate comment list to trigger re-fetch
      queryClient.invalidateQueries({ queryKey: commentKeys.list(postId) })
      onSuccess?.()
    },
    onError: () => {
      setSubmitError('Something went wrong. Please refresh and try again.')
    },
  })

  function onSubmit(data: CommentFormValues) {
    setSubmitError(null)
    commentMutation.mutate(data)
  }

  const isReply = Boolean(parentCommentId)

  return (
    <motion.div
      initial={{ opacity: 0, scale: 0.95 }}
      animate={{ opacity: 1, scale: 1 }}
      exit={{ opacity: 0, scale: 0.95 }}
      transition={springs.modal}
    >
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-3">
        <Textarea
          {...register('body')}
          placeholder="What are your thoughts?"
          className="text-body min-h-[100px] resize-y"
          aria-label="Comment body"
          aria-describedby={errors.body ? 'comment-error' : undefined}
          disabled={isSubmitting || commentMutation.isPending}
        />

        {/* Validation error */}
        {errors.body && (
          <p
            id="comment-error"
            role="alert"
            className="text-label text-destructive"
          >
            {errors.body.message}
          </p>
        )}

        {/* Submit error */}
        {submitError && (
          <p role="alert" className="text-label text-destructive">
            {submitError}
          </p>
        )}

        {/* Form actions */}
        <div className="flex items-center gap-3">
          <Button
            type="submit"
            size="sm"
            className="text-label"
            disabled={isSubmitting || commentMutation.isPending}
          >
            {commentMutation.isPending ? 'Posting...' : 'Post Comment'}
          </Button>

          {/* Cancel button — shown for reply forms */}
          {isReply && onCancel && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="text-label text-muted-foreground"
              onClick={onCancel}
              disabled={commentMutation.isPending}
            >
              Cancel
            </Button>
          )}
        </div>
      </form>
    </motion.div>
  )
}
