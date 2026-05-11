import * as React from 'react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { cn } from '@/lib/utils'

// SECURITY (T-09-01 XSS mitigation): Only remark plugins are used (GFM).
// No rehype plugins that allow raw HTML passthrough are included.
// react-markdown sanitizes HTML by default — user content cannot inject
// <script> tags or event handlers.

type PostBodyProps = {
  content: string
  className?: string
}

/**
 * PostBody — markdown renderer with editorial typography (DESIGN-05).
 * Implements the Midcentury Editorial print-magazine reading experience:
 * - Drop cap on first paragraph via CSS (.drop-cap .prose > p:first-of-type::first-letter)
 * - Pull quote blockquotes: Playfair Display italic, left border 4px primary
 * - Heading hierarchy: font-display, font-bold
 * - Body text: Inter 16px, 1.6 line height
 *
 * XSS mitigation: raw HTML passthrough plugins are intentionally excluded.
 * react-markdown sanitizes by default — user markdown cannot inject scripts.
 */
export function PostBody({ content, className }: PostBodyProps) {
  return (
    <div
      className={cn(
        'drop-cap',
        'prose max-w-none',
        'prose-headings:font-display prose-headings:font-bold prose-headings:text-heading',
        'prose-p:text-body prose-p:leading-[1.6] prose-p:tracking-wide prose-p:mb-6',
        'prose-a:text-accent prose-a:underline',
        'prose-strong:font-bold',
        'prose-blockquote:border-l-4 prose-blockquote:border-primary prose-blockquote:italic',
        'prose-blockquote:font-display prose-blockquote:text-[1.25rem] prose-blockquote:pl-2xl',
        // Code blocks — use muted background for editorial feel
        'prose-code:bg-muted prose-code:px-1 prose-code:rounded-sm',
        // Table styling
        'prose-table:text-body',
        className
      )}
    >
      <ReactMarkdown remarkPlugins={[remarkGfm]}>{content}</ReactMarkdown>
    </div>
  )
}
