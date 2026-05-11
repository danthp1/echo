import * as React from 'react'
import { cn } from '@/lib/utils'

type EditorialRuleProps = {
  label?: string
  className?: string
}

/**
 * EditorialRule — a horizontal rule with an optional centered label.
 * Used as a section divider in the Midcentury Editorial design system.
 * Pattern: thin border line with label text in the center, like print magazine section breaks.
 */
export function EditorialRule({ label, className }: EditorialRuleProps) {
  if (!label) {
    return (
      <hr
        className={cn('border-t border-border my-6', className)}
        role="separator"
      />
    )
  }

  return (
    <div
      className={cn('flex items-center gap-4 my-6', className)}
      role="separator"
    >
      <div className="flex-1 border-t border-border" />
      <span className="text-label text-muted-foreground font-display italic uppercase tracking-widest text-xs">
        {label}
      </span>
      <div className="flex-1 border-t border-border" />
    </div>
  )
}
