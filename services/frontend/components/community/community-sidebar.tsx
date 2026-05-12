'use client'

import { useState } from 'react'
import { Users, Calendar } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { EditorialRule } from '@/components/ui/editorial-rule'
import { apiPost } from '@/lib/api'
import type { Community } from '@/lib/types'
import { formatRelativeTime } from '@/lib/utils'
import { cn } from '@/lib/utils'

interface CommunitySidebarProps {
  community: Community
  className?: string
}

const MAX_VISIBLE_MODS = 5

/**
 * Community sidebar card — description, member count, join/leave, moderators.
 */
export function CommunitySidebar({ community, className }: CommunitySidebarProps) {
  const [isJoined, setIsJoined] = useState(community.isJoined ?? false)
  const [memberCount, setMemberCount] = useState(community.memberCount ?? 0)
  const [descExpanded, setDescExpanded] = useState(false)
  const [joiningLoading, setJoiningLoading] = useState(false)

  const handleJoinLeave = async () => {
    if (joiningLoading) return
    setJoiningLoading(true)
    try {
      if (isJoined) {
        await apiPost(`/communities/${community.id}/leave`, {})
        setIsJoined(false)
        setMemberCount((n) => n - 1)
      } else {
        await apiPost(`/communities/${community.id}/join`, {})
        setIsJoined(true)
        setMemberCount((n) => n + 1)
      }
    } catch {
      // revert on error — no-op since we didn't apply yet
    } finally {
      setJoiningLoading(false)
    }
  }

  const mods = community.moderators ?? []
  const visibleMods = mods.slice(0, MAX_VISIBLE_MODS)
  const hiddenModCount = mods.length - visibleMods.length

  return (
    <aside className={cn('bg-card border border-border rounded-[var(--radius)] p-[var(--space-lg)]', className)}>
      {/* Community name */}
      <h2 className="text-heading font-display font-bold text-foreground mb-2">
        r/{community.slug}
      </h2>

      {/* Description */}
      {community.description && (
        <div className="mb-4">
          <p
            className={cn(
              'text-body text-muted-foreground',
              !descExpanded && 'line-clamp-3'
            )}
          >
            {community.description}
          </p>
          {community.description.length > 120 && (
            <button
              onClick={() => setDescExpanded((v) => !v)}
              className="text-label text-accent hover:underline mt-1"
            >
              {descExpanded ? 'Show less' : 'Show more'}
            </button>
          )}
        </div>
      )}

      {/* Stats */}
      <div className="flex items-center gap-4 mb-4">
        <div className="flex items-center gap-1.5 text-label text-muted-foreground">
          <Users className="h-4 w-4" aria-hidden="true" />
          <span>
            <strong className="text-foreground">{(memberCount ?? 0).toLocaleString()}</strong>{' '}
            members
          </span>
        </div>
        <div className="flex items-center gap-1.5 text-label text-muted-foreground">
          <Calendar className="h-4 w-4" aria-hidden="true" />
          <span>Created {formatRelativeTime(community.createdAt)}</span>
        </div>
      </div>

      {/* Join/Leave button */}
      <Button
        variant={isJoined ? 'outline' : 'default'}
        className="w-full mb-4"
        onClick={handleJoinLeave}
        disabled={joiningLoading}
      >
        {isJoined ? 'Leave Community' : 'Join Community'}
      </Button>

      {/* Moderators */}
      {visibleMods.length > 0 && (
        <>
          <EditorialRule label="Moderators" />
          <ul className="space-y-1">
            {visibleMods.map((mod) => (
              <li key={mod.id} className="text-label text-muted-foreground">
                u/{mod.username}
              </li>
            ))}
            {hiddenModCount > 0 && (
              <li className="text-label text-muted-foreground">
                + {hiddenModCount} more
              </li>
            )}
          </ul>
        </>
      )}
    </aside>
  )
}
