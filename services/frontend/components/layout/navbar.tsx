'use client'

import Link from 'next/link'
import { useState } from 'react'
import { Mail } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import { DarkModeToggle } from '@/components/layout/dark-mode-toggle'
import { NotificationBell } from '@/components/notifications/notification-bell'
import { apiFetch } from '@/lib/api'
import { useRouter } from 'next/navigation'

interface UnreadDMResponse {
  count: number
}

export function NavBar() {
  const [searchQuery, setSearchQuery] = useState('')
  const router = useRouter()

  // DM unread count — polls every 30s
  const { data: dmData } = useQuery<UnreadDMResponse>({
    queryKey: ['messages', 'unread-count'],
    queryFn: () => apiFetch<UnreadDMResponse>('/messages/unread-count'),
    refetchInterval: 30000,
    retry: false,
  })

  const unreadDmCount = dmData?.count ?? 0
  const dmDisplayCount = unreadDmCount > 99 ? '99+' : unreadDmCount > 0 ? String(unreadDmCount) : null

  function handleSearchSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (searchQuery.trim()) {
      router.push(`/search?q=${encodeURIComponent(searchQuery.trim())}`)
    }
  }

  return (
    <header className="sticky top-0 z-50 w-full bg-card border-b border-border">
      <div
        className="mx-auto flex h-14 items-center gap-4 px-4"
        style={{ maxWidth: 'var(--page-max-width)' }}
      >
        {/* Left: site name */}
        <Link
          href="/"
          className="flex-shrink-0 font-display font-bold text-foreground hover:text-accent transition-colors text-lg"
        >
          The Daily Discourse
        </Link>

        {/* Center: search */}
        <form
          onSubmit={handleSearchSubmit}
          className="flex-1 max-w-[400px] mx-auto"
        >
          <Input
            type="search"
            placeholder="Search communities and posts..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="text-label h-9"
          />
        </form>

        {/* Right: notification bell + DM badge + dark mode toggle + auth */}
        <div className="flex items-center gap-1 flex-shrink-0">
          {/* Notification bell */}
          <NotificationBell />

          {/* DM icon with unread count badge */}
          <Link
            href="/inbox#messages"
            aria-label="Direct messages"
            className="relative inline-flex items-center justify-center min-h-[44px] min-w-[44px] text-muted-foreground hover:text-foreground transition-colors rounded-[var(--radius)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <Mail className="h-5 w-5" aria-hidden="true" />
            {dmDisplayCount && (
              <Badge
                variant="destructive"
                className="absolute -top-0.5 -right-0.5 h-4 min-w-4 p-0 flex items-center justify-center text-xs leading-none rounded-full pointer-events-none"
                aria-live="polite"
                aria-label={`${unreadDmCount} unread messages`}
              >
                {dmDisplayCount}
              </Badge>
            )}
          </Link>

          <DarkModeToggle />
          <Button asChild variant="outline" size="sm" className="text-label">
            <Link href="/login">Sign In</Link>
          </Button>
        </div>
      </div>
    </header>
  )
}
