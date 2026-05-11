'use client'

import * as React from 'react'
import { motion } from 'framer-motion'
import { ChevronUp, ChevronDown } from 'lucide-react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { springs } from '@/lib/springs'
import { postKeys, commentKeys } from '@/lib/query-keys'
import { apiPost } from '@/lib/api'
import { cn } from '@/lib/utils'

type VoteTarget = 'post' | 'comment'

type VoteStripProps = {
  targetType: VoteTarget
  targetId: string
  initialScore: number
  initialVote?: 1 | -1 | 0 | null
  orientation?: 'vertical' | 'horizontal'
  className?: string
}

type VoteResponse = {
  score: number
  user_vote: 1 | -1 | 0
}

/**
 * VoteStrip — optimistic voting with spring animation.
 * Renders upvote/downvote buttons with a score display.
 * Uses TanStack Query useMutation with optimistic updates for instant feedback.
 */
export function VoteStrip({
  targetType,
  targetId,
  initialScore,
  initialVote = 0,
  orientation = 'vertical',
  className,
}: VoteStripProps) {
  const queryClient = useQueryClient()
  const [optimisticScore, setOptimisticScore] = React.useState(initialScore)
  const [optimisticVote, setOptimisticVote] = React.useState<1 | -1 | 0>(
    (initialVote as 1 | -1 | 0) ?? 0
  )

  // WR-08: Track the last server-confirmed score/vote via refs.
  // Using state for rollback causes stale-closure bugs under rapid successive votes:
  // the second mutation's onError rolls back to the first mutation's optimistic state
  // rather than the true server state. Refs always read the latest committed value.
  const serverScore = React.useRef(initialScore)
  const serverVote = React.useRef<1 | -1 | 0>((initialVote as 1 | -1 | 0) ?? 0)

  // Invalidate the right query key after vote
  const getQueryKey = React.useCallback(() => {
    if (targetType === 'post') return postKeys.detail(targetId)
    return commentKeys.detail(targetId)
  }, [targetType, targetId])

  const voteMutation = useMutation({
    mutationFn: async (direction: 1 | -1 | 0) => {
      return apiPost<VoteResponse>(`/${targetType}s/${targetId}/vote`, {
        direction,
      })
    },
    onMutate: async (direction) => {
      // Optimistic update — calculate delta from the server-confirmed baseline (WR-08)
      await queryClient.cancelQueries({ queryKey: getQueryKey() })

      // Calculate new score relative to the last server-confirmed score
      const scoreDelta = direction - serverVote.current
      setOptimisticScore(serverScore.current + scoreDelta)
      setOptimisticVote(direction)

      return { previousScore: serverScore.current, previousVote: serverVote.current }
    },
    onError: (_err, _direction, context) => {
      // Rollback to last server-confirmed state (WR-08: not the stale closure snapshot)
      if (context) {
        setOptimisticScore(context.previousScore)
        setOptimisticVote(context.previousVote)
      }
    },
    onSettled: (_data, _error) => {
      // Update server baseline from query cache after settlement
      queryClient.invalidateQueries({ queryKey: getQueryKey() }).then(() => {
        // Refresh refs from the updated cache if the mutation succeeded
        if (_data) {
          serverScore.current = _data.score
          serverVote.current = _data.user_vote
          setOptimisticScore(_data.score)
          setOptimisticVote(_data.user_vote)
        }
      })
    },
  })

  function handleVote(direction: 1 | -1) {
    // Toggle off if same direction, otherwise set
    const newDirection = optimisticVote === direction ? 0 : direction
    voteMutation.mutate(newDirection)
  }

  const isVertical = orientation === 'vertical'
  const containerClass = isVertical
    ? 'flex flex-col items-center gap-0.5'
    : 'flex flex-row items-center gap-1'

  const upvoteActive = optimisticVote === 1
  const downvoteActive = optimisticVote === -1

  return (
    <div
      className={cn(containerClass, 'text-label', className)}
      aria-label={`Vote: ${optimisticScore} points`}
    >
      <motion.button
        whileTap={{ scale: 0.85 }}
        transition={springs.vote}
        onClick={() => handleVote(1)}
        aria-label="Upvote"
        aria-pressed={upvoteActive}
        className={cn(
          'flex items-center justify-center min-h-[44px] w-8 rounded-sm transition-colors',
          'hover:text-[var(--vote-up-active)] hover:bg-muted/60',
          upvoteActive
            ? 'text-[var(--vote-up-active)]'
            : 'text-muted-foreground'
        )}
        disabled={voteMutation.isPending}
      >
        <ChevronUp className="w-4 h-4" strokeWidth={upvoteActive ? 2.5 : 1.5} />
      </motion.button>

      <span
        className={cn(
          'font-bold text-label min-w-[2ch] text-center tabular-nums',
          upvoteActive && 'text-[var(--vote-up-active)]',
          downvoteActive && 'text-[var(--vote-down-active)]',
          !upvoteActive && !downvoteActive && 'text-muted-foreground'
        )}
        aria-atomic="true"
        aria-live="polite"
      >
        {formatScore(optimisticScore)}
      </span>

      <motion.button
        whileTap={{ scale: 0.85 }}
        transition={springs.vote}
        onClick={() => handleVote(-1)}
        aria-label="Downvote"
        aria-pressed={downvoteActive}
        className={cn(
          'flex items-center justify-center min-h-[44px] w-8 rounded-sm transition-colors',
          'hover:text-[var(--vote-down-active)] hover:bg-muted/60',
          downvoteActive
            ? 'text-[var(--vote-down-active)]'
            : 'text-muted-foreground'
        )}
        disabled={voteMutation.isPending}
      >
        <ChevronDown
          className="w-4 h-4"
          strokeWidth={downvoteActive ? 2.5 : 1.5}
        />
      </motion.button>
    </div>
  )
}

function formatScore(score: number): string {
  if (Math.abs(score) >= 1000) {
    return `${(score / 1000).toFixed(1)}k`
  }
  return String(score)
}
