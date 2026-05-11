'use client'

import Link from 'next/link'
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { DarkModeToggle } from '@/components/layout/dark-mode-toggle'
import { useRouter } from 'next/navigation'

export function NavBar() {
  const [searchQuery, setSearchQuery] = useState('')
  const router = useRouter()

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

        {/* Right: dark mode toggle + auth */}
        <div className="flex items-center gap-2 flex-shrink-0">
          <DarkModeToggle />
          <Button asChild variant="outline" size="sm" className="text-label">
            <Link href="/login">Sign In</Link>
          </Button>
        </div>
      </div>
    </header>
  )
}
