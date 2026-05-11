'use client'

import { useRouter } from 'next/navigation'
import { Bell } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { Badge } from '@/components/ui/badge'
import { apiFetch } from '@/lib/api'
import { cn } from '@/lib/utils'

interface UnreadCountResponse {
  count: number
}

/**
 * Bell icon with unread count badge in navbar.
 * Polls /api/notifications/unread-count every 30s via TanStack Query.
 * T-09-03: all API calls go through BFF proxy — token not exposed client-side.
 * T-09-04: navigation uses router.push with hardcoded /inbox path — no URL from payload.
 */
export function NotificationBell({ className }: { className?: string }) {
  const router = useRouter()

  const { data } = useQuery<UnreadCountResponse>({
    queryKey: ['notifications', 'unread-count'],
    queryFn: () => apiFetch<UnreadCountResponse>('/notifications/unread-count'),
    refetchInterval: 30000,
    // Don't throw on error — bell should fail silently
    retry: false,
  })

  const unreadCount = data?.count ?? 0
  // Display: number if <=99, "99+" if more per UI-SPEC
  const displayCount = unreadCount > 99 ? '99+' : unreadCount > 0 ? String(unreadCount) : null

  function handleClick() {
    // T-09-04: navigate to fixed path, never from notification payload
    router.push('/inbox#notifications')
  }

  return (
    <button
      type="button"
      onClick={handleClick}
      aria-label="Notifications"
      className={cn(
        'relative inline-flex items-center justify-center min-h-[44px] min-w-[44px]',
        'text-muted-foreground hover:text-foreground transition-colors',
        'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-[var(--radius)]',
        className
      )}
    >
      <Bell className="h-5 w-5" aria-hidden="true" />
      {displayCount && (
        <Badge
          variant="destructive"
          className="absolute -top-0.5 -right-0.5 h-4 min-w-4 p-0 flex items-center justify-center text-xs leading-none rounded-full pointer-events-none"
          aria-live="polite"
          aria-label={`${unreadCount} unread notifications`}
        >
          {displayCount}
        </Badge>
      )}
    </button>
  )
}
