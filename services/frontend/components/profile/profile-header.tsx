import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { EditorialRule } from '@/components/ui/editorial-rule'
import { formatRelativeTime } from '@/lib/utils'

interface ProfileHeaderProps {
  username: string
  createdAt: string
  displayName?: string
}

/**
 * User profile header — avatar initials, username, member since date.
 * Presentational component. Per UI-SPEC User Profile section.
 */
export function ProfileHeader({ username, createdAt, displayName }: ProfileHeaderProps) {
  // Avatar initials: first two letters of username (uppercase)
  const initials = (displayName ?? username).slice(0, 2).toUpperCase()

  return (
    <div className="mb-6">
      <div className="flex items-center gap-4 mb-4">
        {/* Avatar with initials — no image upload in v1 */}
        <Avatar className="h-20 w-20 text-lg">
          <AvatarFallback className="bg-muted text-muted-foreground font-display font-bold">
            {initials}
          </AvatarFallback>
        </Avatar>

        <div>
          {/* Username in heading typography */}
          <h1 className="text-heading font-display font-bold text-foreground leading-tight">
            u/{username}
          </h1>
          {/* Display name / subtitle — "Curator of..." style */}
          {displayName && (
            <p className="text-body text-muted-foreground italic mt-0.5">
              {displayName}
            </p>
          )}
          {/* Member since */}
          <p className="text-label text-muted-foreground mt-1">
            Member since {formatRelativeTime(createdAt)}
          </p>
        </div>
      </div>

      <EditorialRule />
    </div>
  )
}
