import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import React from 'react'
import { PostBody } from '@/components/post/post-body'

// ── Tests ─────────────────────────────────────────────────────────────────────

describe('DESIGN-05: Editorial Markdown Body', () => {
  it('should render markdown with prose class and editorial typography', () => {
    const { container } = render(
      <PostBody content="# Title\n\nFirst paragraph text here." />
    )

    // Outer wrapper has drop-cap class (scopes CSS drop cap to this component)
    const wrapper = container.firstElementChild as HTMLElement
    expect(wrapper.className).toContain('drop-cap')

    // Wrapper has prose class for @tailwindcss/typography
    expect(wrapper.className).toContain('prose')

    // A heading element (h1-h6) is rendered within the prose container
    // Note: react-markdown v10 in jsdom renders the heading from # syntax
    const headings = screen.getAllByRole('heading')
    expect(headings.length).toBeGreaterThan(0)
    // The heading element should be present in the prose container
    const headingEl = headings[0]
    expect(headingEl).toBeTruthy()
    expect(wrapper.contains(headingEl)).toBe(true)
  })

  it('should NOT use rehype-raw (XSS mitigation)', async () => {
    // Verify PostBody source code does not import rehype plugins
    // We test this by ensuring script tags are escaped/not executed
    const { container } = render(
      <PostBody content="Hello <script>window.__xss_test = true</script> world" />
    )

    // Script tag content should be escaped, not executed
    expect((window as Window & { __xss_test?: boolean }).__xss_test).toBeUndefined()

    // The container should not contain an actual executable script element
    const scripts = container.querySelectorAll('script')
    expect(scripts).toHaveLength(0)
  })

  it('should apply drop cap to first paragraph via CSS', () => {
    const { container } = render(
      <PostBody content="# Title\n\nFirst paragraph text here." />
    )

    // The prose wrapper has the drop-cap class, which scopes the CSS
    // ::first-letter drop cap rule from globals.css
    const wrapper = container.firstElementChild as HTMLElement
    expect(wrapper.className).toContain('drop-cap')

    // PostBody component renders within a drop-cap scoped container
    expect(wrapper).toBeTruthy()
  })
})
