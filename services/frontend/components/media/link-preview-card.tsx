import * as React from 'react'
import { ExternalLink } from 'lucide-react'

interface LinkPreviewCardProps {
  url: string
  ogTitle?: string
  ogImage?: string
  className?: string
}

/**
 * Shows a link preview with og:title and og:image thumbnail for link posts.
 * Falls back to the URL domain if no OGP data is available.
 */
export function LinkPreviewCard({
  url,
  ogTitle,
  ogImage,
  className,
}: LinkPreviewCardProps) {
  let domain = url
  try {
    domain = new URL(url).hostname.replace(/^www\./, '')
  } catch {
    // use raw url if invalid
  }

  // CR-05: Validate URL protocol before setting as href to prevent javascript:/data: XSS
  let safeHref: string
  try {
    const parsed = new URL(url)
    safeHref = parsed.protocol === 'https:' || parsed.protocol === 'http:' ? url : '#'
  } catch {
    safeHref = '#'
  }

  // CR-05: Validate ogImage URL protocol before rendering as src
  const safeOgImage = ogImage && /^https?:\/\//.test(ogImage) ? ogImage : undefined

  return (
    <a
      href={safeHref}
      target="_blank"
      rel="noopener noreferrer"
      className={`group flex items-center gap-3 rounded-[var(--radius)] border border-border bg-muted/40 px-3 py-2 hover:bg-muted transition-colors no-underline ${className ?? ''}`}
      onClick={(e) => e.stopPropagation()}
    >
      {safeOgImage && (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={safeOgImage}
          alt={ogTitle ?? domain}
          className="h-12 w-16 object-cover rounded-[var(--radius-sm)] flex-shrink-0"
        />
      )}
      <div className="flex-1 min-w-0">
        {ogTitle ? (
          <p className="text-label font-medium text-foreground truncate">{ogTitle}</p>
        ) : null}
        <p className="text-label text-muted-foreground truncate">{domain}</p>
      </div>
      <ExternalLink
        className="h-4 w-4 text-accent flex-shrink-0"
        aria-hidden="true"
      />
    </a>
  )
}
