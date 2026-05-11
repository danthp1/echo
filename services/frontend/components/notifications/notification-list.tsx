'use client'

import { useRouter } from 'next/navigation'
import { MessageSquare, Reply, Mail } from 'lucide-react'
import { formatRelativeTime } from '@/lib/utils'
import { cn } from '@/lib/utils'

export type NotificationType = 'reply_to_post' | 'reply_to_comment' | 'new_dm'

export interface Notification {
  id: string
  type: NotificationType
  isRead: boolean
  createdAt: string
  actorUsername: string
  // Context fields depending on type
  postId?: string
  postTitle?: string
  community?: string
  commentId?: string
  conversationId?: string
}

interface NotificationListProps {
  notifications: Notification[]
  onMarkRead?: (id: string) => void
  onMarkAllRead?: () => void
  className?: string
}

/**
 * Notification list with three types:
 * - reply_to_post: MessageSquare icon — "u/[author] commented on your post '[title]'"
 * - reply_to_comment: Reply icon — "u/[author] replied to your comment in '[post title]'"
 * - new_dm: Mail icon — "u/[author] sent you a message"
 *
 * T-09-04 mitigation: navigation paths constructed from community/post IDs — never raw URLs from payload.
 * T-09-06 mitigation: router.push with safe constructed paths — no open redirect from notification data.
 */
export function NotificationList({
  notifications,
  onMarkRead,
  onMarkAllRead,
  className,
}: NotificationListProps) {
  const router = useRouter()

  if (notifications.length === 0) {
    return (
      <div className={cn('text-center py-12', className)}>
        <p className="text-heading font-display font-bold text-muted-foreground mb-2">
          No notifications.
        </p>
        <p className="text-body text-muted-foreground">
          You&rsquo;re all caught up.
        </p>
      </div>
    )
  }

  function getNotificationCopy(notification: Notification): string {
    const actor = `u/${notification.actorUsername}`
    // Truncate post title to 60 chars per UI-SPEC
    const truncatedTitle = notification.postTitle
      ? notification.postTitle.length > 60
        ? notification.postTitle.slice(0, 57) + '...'
        : notification.postTitle
      : ''

    switch (notification.type) {
      case 'reply_to_post':
        return `${actor} commented on your post '${truncatedTitle}'`
      case 'reply_to_comment':
        return `${actor} replied to your comment in '${truncatedTitle}'`
      case 'new_dm':
        return `${actor} sent you a message`
      default:
        return `New notification from ${actor}`
    }
  }

  function getNotificationIcon(type: NotificationType) {
    switch (type) {
      case 'reply_to_post':
        return <MessageSquare className="h-4 w-4 shrink-0" aria-hidden="true" />
      case 'reply_to_comment':
        return <Reply className="h-4 w-4 shrink-0" aria-hidden="true" />
      case 'new_dm':
        return <Mail className="h-4 w-4 shrink-0" aria-hidden="true" />
    }
  }

  // T-09-04 / T-09-06: construct safe paths from community/post IDs
  function getNotificationHref(notification: Notification): string {
    switch (notification.type) {
      case 'reply_to_post':
        if (notification.community && notification.postId) {
          return `/r/${notification.community}/comments/${notification.postId}`
        }
        return '/inbox'
      case 'reply_to_comment':
        if (notification.community && notification.postId) {
          const base = `/r/${notification.community}/comments/${notification.postId}`
          return notification.commentId ? `${base}#comment-${notification.commentId}` : base
        }
        return '/inbox'
      case 'new_dm':
        return '/inbox#messages'
      default:
        return '/inbox'
    }
  }

  function handleNotificationClick(notification: Notification) {
    onMarkRead?.(notification.id)
    // T-09-06: always use router.push with safe constructed path
    router.push(getNotificationHref(notification))
  }

  return (
    <div className={cn('space-y-1', className)}>
      {/* Mark all read button */}
      {notifications.some((n) => !n.isRead) && onMarkAllRead && (
        <div className="flex justify-end pb-3">
          <button
            type="button"
            onClick={onMarkAllRead}
            className="text-label text-muted-foreground hover:text-foreground transition-colors"
          >
            Mark all as read
          </button>
        </div>
      )}

      {notifications.map((notification) => (
        <button
          key={notification.id}
          type="button"
          onClick={() => handleNotificationClick(notification)}
          className={cn(
            'w-full text-left flex items-start gap-3 px-4 py-3 rounded-[var(--radius)]',
            'hover:bg-muted transition-colors',
            // Unread indicator: accent left border
            !notification.isRead && 'border-l-2 border-accent pl-[14px]',
            notification.isRead && 'border-l-2 border-transparent pl-[14px]'
          )}
        >
          {/* Icon */}
          <span className={cn(
            'mt-0.5',
            !notification.isRead ? 'text-accent' : 'text-muted-foreground'
          )}>
            {getNotificationIcon(notification.type)}
          </span>

          {/* Copy + timestamp */}
          <div className="flex-1 min-w-0">
            <p className={cn(
              'text-label text-foreground leading-snug',
              !notification.isRead && 'font-medium'
            )}>
              {getNotificationCopy(notification)}
            </p>
            <time
              dateTime={notification.createdAt}
              className="text-label text-muted-foreground mt-0.5 block"
            >
              {formatRelativeTime(notification.createdAt)}
            </time>
          </div>
        </button>
      ))}
    </div>
  )
}
