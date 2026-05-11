'use client'

import { useState, useRef, useCallback } from 'react'
import { useRouter } from 'next/navigation'
import { Search, X } from 'lucide-react'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'

interface AutocompleteResult {
  type: 'community' | 'post'
  name: string
  slug?: string
}

interface SearchBarProps {
  defaultValue?: string
  className?: string
}

/**
 * Full-text search input with community autocomplete dropdown.
 * Debounced 300ms for autocomplete API calls (T-09-05 accepted — SSRF mitigated by
 * fixed backend URL pattern; query param is never used to construct arbitrary fetch targets).
 */
export function SearchBar({ defaultValue = '', className }: SearchBarProps) {
  const router = useRouter()
  const [query, setQuery] = useState(defaultValue)
  const [suggestions, setSuggestions] = useState<AutocompleteResult[]>([])
  const [isOpen, setIsOpen] = useState(false)
  const debounceTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const containerRef = useRef<HTMLDivElement>(null)

  // Debounced autocomplete fetch (300ms)
  const fetchSuggestions = useCallback((value: string) => {
    if (debounceTimer.current) {
      clearTimeout(debounceTimer.current)
    }

    if (!value.trim() || value.length < 2) {
      setSuggestions([])
      setIsOpen(false)
      return
    }

    debounceTimer.current = setTimeout(async () => {
      try {
        const res = await fetch(
          `/api/search/autocomplete?prefix=${encodeURIComponent(value)}`
        )
        if (!res.ok) return
        const data = await res.json() as AutocompleteResult[]
        setSuggestions(data)
        setIsOpen(data.length > 0)
      } catch {
        // Autocomplete errors are non-critical — suppress silently
        setSuggestions([])
      }
    }, 300)
  }, [])

  function handleInputChange(e: React.ChangeEvent<HTMLInputElement>) {
    const value = e.target.value
    setQuery(value)
    fetchSuggestions(value)
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (query.trim()) {
      setIsOpen(false)
      router.push(`/search?q=${encodeURIComponent(query.trim())}`)
    }
  }

  function handleCommunitySelect(slug: string) {
    setIsOpen(false)
    setQuery('')
    router.push(`/r/${slug}`)
  }

  function handleBlur(e: React.FocusEvent) {
    // Close dropdown when focus leaves the container
    if (!containerRef.current?.contains(e.relatedTarget as Node)) {
      setTimeout(() => setIsOpen(false), 150)
    }
  }

  function clearQuery() {
    setQuery('')
    setSuggestions([])
    setIsOpen(false)
  }

  return (
    <div
      ref={containerRef}
      className={cn('relative', className)}
      onBlur={handleBlur}
    >
      <form onSubmit={handleSubmit} className="relative">
        <Search
          className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground pointer-events-none"
          aria-hidden="true"
        />
        <Input
          type="search"
          placeholder="Search posts and communities..."
          value={query}
          onChange={handleInputChange}
          className="pl-9 pr-8 text-label h-9"
          aria-label="Search"
          aria-expanded={isOpen}
          aria-autocomplete="list"
          aria-controls={isOpen ? 'search-autocomplete' : undefined}
        />
        {query && (
          <button
            type="button"
            onClick={clearQuery}
            className="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground transition-colors"
            aria-label="Clear search"
          >
            <X className="h-4 w-4" />
          </button>
        )}
      </form>

      {/* Autocomplete dropdown */}
      {isOpen && suggestions.length > 0 && (
        <ul
          id="search-autocomplete"
          role="listbox"
          aria-label="Search suggestions"
          className="absolute top-full left-0 right-0 z-50 mt-1 bg-popover border border-border rounded-[var(--radius)] shadow-md overflow-hidden"
        >
          {suggestions.map((item, idx) => (
            <li key={idx} role="option" aria-selected={false}>
              {item.type === 'community' && item.slug ? (
                <button
                  type="button"
                  className="w-full text-left px-3 py-2 text-label hover:bg-muted transition-colors"
                  onClick={() => handleCommunitySelect(item.slug!)}
                >
                  <span className="text-muted-foreground">r/</span>
                  <span className="font-medium text-foreground">{item.name}</span>
                </button>
              ) : (
                <button
                  type="button"
                  className="w-full text-left px-3 py-2 text-label hover:bg-muted transition-colors"
                  onClick={() => {
                    setIsOpen(false)
                    router.push(`/search?q=${encodeURIComponent(item.name)}`)
                  }}
                >
                  <Search className="inline h-3 w-3 mr-2 text-muted-foreground" />
                  <span className="text-foreground">{item.name}</span>
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
