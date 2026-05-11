import * as React from 'react'
import { Alert } from '@/components/ui/alert'

type RemovedPlaceholderProps = {
  type: 'removed' | 'deleted'
}

/**
 * RemovedPlaceholder — editorial tombstone for removed or deleted content.
 * Shows the standard Reddit-style placeholder text per UI-SPEC copywriting.
 * No animation — static tombstone.
 */
export function RemovedPlaceholder({ type }: RemovedPlaceholderProps) {
  const text =
    type === 'removed'
      ? '[removed] - This content was removed by a moderator.'
      : '[deleted] - This content was deleted by its author.'

  return (
    <Alert variant="muted" className="my-2">
      <p className="text-label italic text-muted-foreground">{text}</p>
    </Alert>
  )
}
