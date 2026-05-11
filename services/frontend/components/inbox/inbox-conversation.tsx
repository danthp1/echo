'use client'

import { ScrollArea } from '@/components/ui/scroll-area'
import { formatRelativeTime } from '@/lib/utils'
import { cn } from '@/lib/utils'

interface Message {
  id: string
  senderId: string
  senderUsername: string
  body: string
  createdAt: string
  isRead: boolean
}

interface InboxConversationProps {
  messages: Message[]
  currentUserId: string
  otherUsername: string
  className?: string
}

/**
 * DM conversation view — messages alternate sides based on sender.
 * Sent messages: right-aligned, received: left-aligned.
 */
export function InboxConversation({
  messages,
  currentUserId,
  otherUsername,
  className,
}: InboxConversationProps) {
  if (messages.length === 0) {
    return (
      <div className={cn('flex items-center justify-center h-full', className)}>
        <p className="text-label text-muted-foreground">
          Start a conversation with u/{otherUsername}
        </p>
      </div>
    )
  }

  return (
    <ScrollArea className={cn('h-full px-4 py-4', className)}>
      <div className="flex flex-col gap-4">
        {messages.map((message) => {
          const isSent = message.senderId === currentUserId
          return (
            <div
              key={message.id}
              className={cn(
                'flex flex-col max-w-[75%]',
                isSent ? 'self-end items-end' : 'self-start items-start'
              )}
            >
              {/* Message bubble */}
              <div
                className={cn(
                  'px-4 py-2 rounded-[var(--radius)] text-body',
                  isSent
                    ? 'bg-primary text-primary-foreground'
                    : 'bg-card border border-border text-foreground'
                )}
              >
                {message.body}
              </div>

              {/* Timestamp */}
              <time
                dateTime={message.createdAt}
                className="text-label text-muted-foreground mt-1"
              >
                {formatRelativeTime(message.createdAt)}
              </time>
            </div>
          )
        })}
      </div>
    </ScrollArea>
  )
}
