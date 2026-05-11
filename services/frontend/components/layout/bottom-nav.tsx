'use client'

import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { Home, TrendingUp, Globe, PenLine, Settings } from 'lucide-react'
import { cn } from '@/lib/utils'

const BOTTOM_NAV_LINKS = [
  { href: '/', label: 'Home', icon: Home },
  { href: '/popular', label: 'Popular', icon: TrendingUp },
  { href: '/all', label: 'All', icon: Globe },
  { href: '/submit', label: 'Create', icon: PenLine },
  { href: '/settings', label: 'Settings', icon: Settings },
] as const

interface BottomNavProps {
  className?: string
}

export function BottomNav({ className }: BottomNavProps) {
  const pathname = usePathname()

  return (
    <nav
      className={cn(
        'fixed bottom-0 left-0 right-0 z-40',
        'h-[var(--bottom-nav-height)] bg-card border-t border-border',
        'flex items-center justify-around px-2',
        className
      )}
    >
      {BOTTOM_NAV_LINKS.map(({ href, label, icon: Icon }) => {
        const isActive = pathname === href
        return (
          <Link
            key={href}
            href={href}
            aria-label={label}
            className={cn(
              'flex flex-col items-center justify-center gap-0.5 flex-1',
              'min-h-[44px] text-xs transition-colors',
              'rounded-[var(--radius-sm)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
              isActive ? 'text-primary' : 'text-muted-foreground hover:text-foreground'
            )}
          >
            <Icon className="h-5 w-5" aria-hidden="true" />
            <span className="sr-only">{label}</span>
          </Link>
        )
      })}
    </nav>
  )
}
