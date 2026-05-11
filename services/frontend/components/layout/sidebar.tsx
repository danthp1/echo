'use client'

import { usePathname } from 'next/navigation'
import Link from 'next/link'
import { Home, TrendingUp, Globe, PenLine, Settings, HelpCircle } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { Logo } from '@/components/ui/logo'
import { Separator } from '@/components/ui/separator'
import { DarkModeToggle } from '@/components/layout/dark-mode-toggle'
import { Button } from '@/components/ui/button'
import { getCurrentUser, logout } from '@/lib/auth-client'
import { cn } from '@/lib/utils'

const NAV_LINKS = [
  { href: '/', label: 'Home', icon: Home },
  { href: '/popular', label: 'Popular', icon: TrendingUp },
  { href: '/all', label: 'All', icon: Globe },
] as const

type NavLinkItem = { href: string; label: string; icon: React.ComponentType<{ className?: string }> }

function NavLink({ href, label, icon: Icon }: NavLinkItem) {
  const pathname = usePathname()
  const isActive = pathname === href

  return (
    <Link
      href={href}
      className={cn(
        'flex items-center gap-3 px-4 py-3 rounded-[var(--radius)] text-sm transition-colors',
        isActive
          ? 'bg-accent text-primary border-l-2 border-primary font-medium'
          : 'text-foreground hover:bg-muted'
      )}
    >
      <Icon className="h-4 w-4" />
      {label}
    </Link>
  )
}

interface SidebarProps {
  className?: string
}

export function Sidebar({ className }: SidebarProps) {
  const { data: user } = useQuery({
    queryKey: ['auth', 'me'],
    queryFn: () => getCurrentUser(),
    retry: false,
  })

  return (
    <aside
      className={cn(
        'fixed left-0 top-0 h-full w-[var(--sidebar-width)] z-40',
        'flex flex-col border-r border-border bg-card',
        className
      )}
    >
      {/* Logo header */}
      <div className="p-4 border-b border-border">
        <Link href="/" className="flex items-center gap-3">
          <Logo className="h-8 w-auto text-primary" />
          <span className="font-display font-bold text-foreground">Editorial Echo</span>
        </Link>
      </div>

      {/* Primary nav */}
      <nav className="flex-1 p-3 space-y-1">
        {NAV_LINKS.map((link) => (
          <NavLink key={link.href} href={link.href} label={link.label} icon={link.icon} />
        ))}
        <Separator className="my-2" />
        <NavLink href="/submit" label="Create Post" icon={PenLine} />
        <Separator className="my-2" />
        <NavLink href="/settings" label="Settings" icon={Settings} />
        <NavLink href="/help" label="Help" icon={HelpCircle} />
      </nav>

      {/* Bottom: dark mode toggle + auth block */}
      <div className="p-3 border-t border-border space-y-2">
        <DarkModeToggle />
        {user ? (
          <div className="flex items-center gap-3 px-4 py-2">
            <span className="text-sm text-foreground flex-1 truncate">{user.username}</span>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => logout()}
            >
              Sign Out
            </Button>
          </div>
        ) : (
          <div className="flex flex-col gap-1">
            <Button asChild variant="default" size="sm" className="w-full">
              <Link href="/login">Sign In</Link>
            </Button>
            <Button asChild variant="outline" size="sm" className="w-full">
              <Link href="/register">Create Account</Link>
            </Button>
          </div>
        )}
      </div>
    </aside>
  )
}
