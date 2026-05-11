'use client'

import { motion } from 'framer-motion'
import { ChevronUp, ChevronDown } from 'lucide-react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { springs } from '@/lib/springs'
import { postKeys } from '@/lib/query-keys'
import { apiPost } from '@/lib/api'
import { cn } from '@/lib/utils'

interface VoteStripProps {
  targetId: string
  targetType: 'post' | 'comment'
  initialScore: number
  initialVote: 'up' | 'down' | null
  /** Called instead of voting when user is not authenticated */
  onRequireAuth?: () => void
}

interface VoteState {
  score: number
  userVote: 'up' | 'down' | null
}

/**
 * Optimistic voting strip with spring animations per D-05.
 * Uses TanStack Query useMutation with onMutate/onError/onSettled pattern.
 */
export function VoteStrip({
  targetId,
  targetType,
  initialScore,
  initialVote,
  onRequireAuth,
}: VoteStripProps) {
  const queryClient = useQueryClient()
  const [localState, setLocalState] = useState<VoteState>({
    score: initialScore,
    userVote: initialVote,
  })

  const mutation = useMutation({
    mutationFn: async (direction: 'up' | 'down') => {
      return apiPost(`/votes`, {
        target_id: targetId,
        target_type: targetType,
        direction,
      })
    },
    onMutate: async (direction: 'up' | 'down') => {
      // Cancel in-flight queries to prevent optimistic overwrite
      await queryClient.cancelQueries({ queryKey: postKeys.detail(targetId) })

      // Snapshot for rollback
      const previousState = { ...localState }

      // Optimistically update local state
      setLocalState((prev) => {
        const wasSameDir = prev.userVote === direction
        if (wasSameDir) {
          // Toggle off: remove vote
          return {
            score: direction === 'up' ? prev.score - 1 : prev.score + 1,
            userVote: null,
          }
        } else if (prev.userVote === null) {
          // New vote
          return {
            score: direction === 'up' ? prev.score + 1 : prev.score - 1,
            userVote: direction,
          }
        } else {
          // Switch direction: e.g. downvote -> upvote = +2
          return {
            score: direction === 'up' ? prev.score + 2 : prev.score - 2,
            userVote: direction,
          }
        }
      })

      return { previousState }
    },
    onError: (_err, _direction, context) => {
      if (context?.previousState) {
        setLocalState(context.previousState)
      }
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: postKeys.detail(targetId) })
    },
  })

  const handleVote = (direction: 'up' | 'down') => {
    if (onRequireAuth) {
      onRequireAuth()
      return
    }
    mutation.mutate(direction)
  }

  const { score, userVote } = localState

  return (
    <div className="flex items-center gap-1 min-h-[44px]">
      <motion.button
        aria-label="Upvote"
        aria-pressed={userVote === 'up'}
        onClick={() => handleVote('up')}
        whileTap={{ scale: 0.85 }}
        transition={springs.vote}
        className={cn(
          'flex items-center justify-center h-[44px] w-[44px] rounded-[var(--radius)] transition-colors',
          'hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
          userVote === 'up'
            ? 'text-[var(--vote-up-active)]'
            : 'text-muted-foreground hover:text-[var(--vote-up-active)]'
        )}
      >
        <ChevronUp className="h-5 w-5" aria-hidden="true" />
      </motion.button>

      <span
        className={cn(
          'text-label font-medium min-w-[2ch] text-center tabular-nums',
          userVote === 'up' && 'text-[var(--vote-up-active)]',
          userVote === 'down' && 'text-[var(--vote-down-active)]',
          userVote === null && 'text-muted-foreground'
        )}
        aria-live="polite"
        aria-atomic="true"
      >
        {score}
      </span>

      <motion.button
        aria-label="Downvote"
        aria-pressed={userVote === 'down'}
        onClick={() => handleVote('down')}
        whileTap={{ scale: 0.85 }}
        transition={springs.vote}
        className={cn(
          'flex items-center justify-center h-[44px] w-[44px] rounded-[var(--radius)] transition-colors',
          'hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
          userVote === 'down'
            ? 'text-[var(--vote-down-active)]'
            : 'text-muted-foreground hover:text-[var(--vote-down-active)]'
        )}
      >
        <ChevronDown className="h-5 w-5" aria-hidden="true" />
      </motion.button>
    </div>
  )
}
