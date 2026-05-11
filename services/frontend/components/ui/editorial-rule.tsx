import * as React from 'react'
import { Separator } from '@/components/ui/separator'
import { cn } from '@/lib/utils'

interface EditorialRuleProps {
  label?: string
  className?: string
}

/**
 * Horizontal editorial rule — thin 1px border line, optionally with a centered label.
 * Used as a visual divider between sections (e.g., in CommunitySidebar).
 */
export function EditorialRule({ label, className }: EditorialRuleProps) {
  if (!label) {
    return <Separator className={cn('my-4', className)} />
  }

  return (
    <div className={cn('relative flex items-center my-4', className)}>
      <Separator className="flex-1" />
      <span className="relative z-10 px-3 bg-background text-label text-muted-foreground whitespace-nowrap">
        {label}
      </span>
      <Separator className="flex-1" />
    </div>
  )
}
