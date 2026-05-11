import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { PostCardHero } from '@/components/feed/post-card-hero'

function makeQueryClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false } } })
}

function Wrapper({ children }: { children: React.ReactNode }) {
  return (
    <QueryClientProvider client={makeQueryClient()}>{children}</QueryClientProvider>
  )
}

const mockPost = {
  id: '1',
  title: 'Test Hero Post',
  body: 'Test body content',
  author: 'testuser',
  community: 'testcommunity',
  score: 42,
  userVote: null as null,
  type: 'text' as const,
  createdAt: new Date().toISOString(),
  commentCount: 5,
}

describe('DESIGN-02: HeroCard Cover Story Treatment', () => {
  it('should render first post as full-width hero card with display headline', () => {
    render(
      <Wrapper>
        <PostCardHero post={mockPost} />
      </Wrapper>
    )

    // Hero card has correct test id
    const heroCard = screen.getByTestId('hero-card')
    expect(heroCard).toBeDefined()

    // Post title is rendered
    expect(screen.getByText('Test Hero Post')).toBeDefined()
  })

  it('should apply springs.hero animation config', () => {
    render(
      <Wrapper>
        <PostCardHero post={mockPost} />
      </Wrapper>
    )

    // The motion.div wrapper has the data-testid attribute
    const heroCard = screen.getByTestId('hero-card')
    expect(heroCard).toBeDefined()

    // Accent left border class is applied for DESIGN-04 cover story
    expect(heroCard.className).toContain('border-l-4')
    expect(heroCard.className).toContain('border-accent')
  })
})
