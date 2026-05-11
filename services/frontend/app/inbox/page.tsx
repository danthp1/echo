'use client'

import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Mail, ArrowLeft } from 'lucide-react'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { EditorialRule } from '@/components/ui/editorial-rule'
import { InboxConversation } from '@/components/inbox/inbox-conversation'
import { NotificationList } from '@/components/notifications/notification-list'
import type { Notification } from '@/components/notifications/notification-list'
import { apiFetch, apiPost } from '@/lib/api'
import { formatRelativeTime } from '@/lib/utils'
import { cn } from '@/lib/utils'
import { userKeys } from '@/lib/query-keys'

interface Conversation {
  id: string
  otherUserId: string
  otherUsername: string
  lastMessage: string
  lastMessageAt: string
  unreadCount: number
}

interface Message {
  id: string
  senderId: string
  senderUsername: string
  body: string
  createdAt: string
  isRead: boolean
}

interface ConversationsResponse {
  conversations: Conversation[]
}

interface MessagesResponse {
  messages: Message[]
}

interface NotificationsResponse {
  notifications: Notification[]
}

/**
 * Inbox page — Messages and Notifications tabs.
 * Two-panel on desktop (conversation list 4 cols, thread 8 cols).
 * Client Component for reactive read/unread state updates.
 * T-09-02: all mutations use BFF proxy with sameSite:lax HttpOnly cookie.
 */
export default function InboxPage() {
  const queryClient = useQueryClient()
  const [selectedConversationId, setSelectedConversationId] = useState<string | null>(null)
  const [messageBody, setMessageBody] = useState('')
  const [showConversationList, setShowConversationList] = useState(true)

  // Fetch current user for message alignment (CR-04: was hardcoded to '')
  const { data: meData } = useQuery({
    queryKey: userKeys.me(),
    queryFn: () => apiFetch<{ id: string; username: string }>('/auth/me'),
  })

  // Fetch conversations
  const { data: conversationsData, isLoading: isLoadingConversations } =
    useQuery<ConversationsResponse>({
      queryKey: ['messages', 'conversations'],
      queryFn: () => apiFetch<ConversationsResponse>('/messages/conversations'),
    })

  // Fetch messages for selected conversation
  const { data: messagesData, isLoading: isLoadingMessages } =
    useQuery<MessagesResponse>({
      queryKey: ['messages', selectedConversationId],
      queryFn: () =>
        apiFetch<MessagesResponse>(`/messages/conversations/${selectedConversationId}`),
      enabled: !!selectedConversationId,
    })

  // Fetch notifications
  const { data: notificationsData, isLoading: isLoadingNotifications } =
    useQuery<NotificationsResponse>({
      queryKey: ['notifications'],
      queryFn: () => apiFetch<NotificationsResponse>('/notifications'),
    })

  // Mark conversation as read
  const markReadMutation = useMutation({
    mutationFn: (conversationId: string) =>
      apiPost(`/messages/conversations/${conversationId}/read`, {}),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['messages', 'conversations'] })
      queryClient.invalidateQueries({ queryKey: ['notifications', 'unread-count'] })
    },
  })

  // Mark notification as read
  const markNotificationReadMutation = useMutation({
    mutationFn: (notificationId: string) =>
      apiPost(`/notifications/${notificationId}/read`, {}),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notifications'] })
      queryClient.invalidateQueries({ queryKey: ['notifications', 'unread-count'] })
    },
  })

  // Mark all notifications as read
  const markAllNotificationsReadMutation = useMutation({
    mutationFn: () => apiPost('/notifications/read-all', {}),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notifications'] })
      queryClient.invalidateQueries({ queryKey: ['notifications', 'unread-count'] })
    },
  })

  // Send message
  const sendMessageMutation = useMutation({
    mutationFn: (body: string) =>
      apiPost(`/messages/conversations/${selectedConversationId}`, { body }),
    onSuccess: () => {
      setMessageBody('')
      queryClient.invalidateQueries({ queryKey: ['messages', selectedConversationId] })
      queryClient.invalidateQueries({ queryKey: ['messages', 'conversations'] })
    },
  })

  const conversations = conversationsData?.conversations ?? []
  const messages = messagesData?.messages ?? []
  const notifications = notificationsData?.notifications ?? []

  const selectedConversation = conversations.find((c) => c.id === selectedConversationId)

  // CR-04: Derive currentUserId from session — was hardcoded to '' causing all messages to render as "received"
  const currentUserId = meData?.id ?? ''

  function handleSelectConversation(conv: Conversation) {
    setSelectedConversationId(conv.id)
    setShowConversationList(false)
    markReadMutation.mutate(conv.id)
  }

  function handleSendMessage(e: React.FormEvent) {
    e.preventDefault()
    if (messageBody.trim() && selectedConversationId) {
      sendMessageMutation.mutate(messageBody.trim())
    }
  }

  return (
    <main className="min-h-screen bg-background py-[var(--space-xl)]">
      <div
        className="max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)] lg:px-[var(--space-xl)]"
      >
        <EditorialRule label="Inbox" />
        <h1 className="text-headline font-display font-bold text-foreground mb-6">
          Inbox
        </h1>

        <Tabs defaultValue="messages">
          <TabsList className="mb-6">
            <TabsTrigger value="messages">Messages</TabsTrigger>
            <TabsTrigger value="notifications">Notifications</TabsTrigger>
          </TabsList>

          {/* ── Messages Tab ─────────────────────────────────────────────── */}
          <TabsContent value="messages">
            {isLoadingConversations ? (
              <div className="space-y-3">
                {Array.from({ length: 3 }).map((_, i) => (
                  <div key={i} className="flex items-center gap-3 p-4 bg-card rounded-[var(--radius)] border border-border">
                    <Skeleton className="h-10 w-10 rounded-full" />
                    <div className="flex-1 space-y-2">
                      <Skeleton className="h-4 w-1/3" />
                      <Skeleton className="h-3 w-2/3" />
                    </div>
                  </div>
                ))}
              </div>
            ) : conversations.length === 0 ? (
              <div className="text-center py-16">
                <Mail className="h-12 w-12 text-primary mx-auto mb-4" aria-hidden="true" />
                <p className="text-heading font-display font-bold text-muted-foreground mb-2">
                  Your inbox is empty.
                </p>
                <p className="text-body text-muted-foreground">
                  When someone messages you, it will appear here.
                </p>
              </div>
            ) : (
              /* Two-panel layout */
              <div className="grid grid-cols-1 lg:grid-cols-12 gap-[var(--space-md)] min-h-[600px]">
                  {/* Left panel: conversation list with card wrapper (4 cols on desktop) */}
                  <div
                    className={cn(
                      'lg:col-span-4 border-r border-border',
                      // Mobile: show/hide based on state
                      !showConversationList && 'hidden lg:block'
                    )}
                  >
                    <div className="bg-card rounded-[var(--radius)] divide-y divide-border">
                    {conversations.map((conv) => (
                      <button
                        key={conv.id}
                        type="button"
                        onClick={() => handleSelectConversation(conv)}
                        className={cn(
                          'w-full text-left px-4 py-3 hover:bg-muted transition-colors',
                          selectedConversationId === conv.id && 'bg-muted'
                        )}
                      >
                        <div className="flex items-center justify-between mb-1">
                          <span
                            className={cn(
                              'text-label text-foreground',
                              conv.unreadCount > 0 && 'font-bold'
                            )}
                          >
                            u/{conv.otherUsername}
                          </span>
                          <div className="flex items-center gap-2">
                            {conv.unreadCount > 0 && (
                              <Badge variant="default" className="h-4 text-xs px-1.5">
                                {conv.unreadCount}
                              </Badge>
                            )}
                            <time
                              dateTime={conv.lastMessageAt}
                              className="text-label text-muted-foreground"
                            >
                              {formatRelativeTime(conv.lastMessageAt)}
                            </time>
                          </div>
                        </div>
                        <p
                          className={cn(
                            'text-label text-muted-foreground truncate',
                            conv.unreadCount > 0 && 'text-foreground font-medium'
                          )}
                        >
                          {conv.lastMessage}
                        </p>
                      </button>
                    ))}
                  </div>
                </div>

                {/* Right panel: message thread (8 cols on desktop) */}
                <div
                  className={cn(
                    'lg:col-span-8 flex flex-col',
                    showConversationList && 'hidden lg:flex'
                  )}
                >
                  {/* Mobile back button */}
                  <button
                    type="button"
                    onClick={() => setShowConversationList(true)}
                    className="lg:hidden flex items-center gap-2 text-label text-muted-foreground hover:text-foreground transition-colors mb-3"
                  >
                    <ArrowLeft className="h-4 w-4" />
                    Back to conversations
                  </button>

                  {selectedConversation ? (
                    <Card className="flex-1 flex flex-col overflow-hidden bg-card">
                      <div className="px-4 py-3 border-b border-border">
                        <h2 className="text-headline font-display text-foreground">
                          Conversation with u/{selectedConversation.otherUsername}
                        </h2>
                      </div>

                      {/* Message thread */}
                      <div className="flex-1 overflow-hidden min-h-[400px]">
                        {isLoadingMessages ? (
                          <div className="p-4 space-y-3">
                            {Array.from({ length: 3 }).map((_, i) => (
                              <Skeleton key={i} className="h-10 w-2/3" />
                            ))}
                          </div>
                        ) : (
                          <InboxConversation
                            messages={messages}
                            currentUserId={currentUserId}
                            otherUsername={selectedConversation.otherUsername}
                            className="h-full"
                          />
                        )}
                      </div>

                      {/* Send message form */}
                      <div className="border-t border-border p-4">
                        <form onSubmit={handleSendMessage} className="flex flex-col gap-2">
                          <Textarea
                            placeholder="Write a message..."
                            value={messageBody}
                            onChange={(e) => setMessageBody(e.target.value)}
                            className="text-body resize-none"
                            rows={3}
                          />
                          <div className="flex justify-end">
                            <Button
                              type="submit"
                              size="sm"
                              disabled={!messageBody.trim() || sendMessageMutation.isPending}
                              className="text-label"
                            >
                              {sendMessageMutation.isPending ? 'Sending...' : 'Send Message'}
                            </Button>
                          </div>
                        </form>
                      </div>
                    </Card>
                  ) : (
                    <div className="flex-1 flex items-center justify-center text-label text-muted-foreground">
                      Select a conversation to view messages
                    </div>
                  )}
                </div>
              </div>
            )}
          </TabsContent>

          {/* ── Notifications Tab ─────────────────────────────────────────── */}
          <TabsContent value="notifications">
            {isLoadingNotifications ? (
              <div className="space-y-3">
                {Array.from({ length: 5 }).map((_, i) => (
                  <div key={i} className="flex items-center gap-3 p-3 bg-card rounded-[var(--radius)] border border-border">
                    <Skeleton className="h-4 w-4 rounded" />
                    <div className="flex-1 space-y-1">
                      <Skeleton className="h-4 w-3/4" />
                      <Skeleton className="h-3 w-1/4" />
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <NotificationList
                notifications={notifications}
                onMarkRead={(id) => markNotificationReadMutation.mutate(id)}
                onMarkAllRead={() => markAllNotificationsReadMutation.mutate()}
              />
            )}
          </TabsContent>
        </Tabs>
      </div>
    </main>
  )
}
