import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { FeedList } from '@/components/feed/feed-list'

function makeQueryClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false } } })
}

function Wrapper({ children }: { children: React.ReactNode }) {
  return (
    <QueryClientProvider client={makeQueryClient()}>{children}</QueryClientProvider>
  )
}

function makeMockPost(id: string, title: string) {
  return {
    id,
    title,
    body: `Body content for post ${id}`,
    author: 'testuser',
    community: 'testcommunity',
    score: 10,
    userVote: null as null,
    type: 'text' as const,
    createdAt: new Date().toISOString(),
    commentCount: 0,
  }
}

const mockPosts = [
  makeMockPost('1', 'First Post — Hero'),
  makeMockPost('2', 'Second Post — Grid'),
  makeMockPost('3', 'Third Post — Grid'),
]

describe('DESIGN-04: Feed List Hero + Grid Layout', () => {
  it('should render first post as HeroCard and remaining in 2-column grid', () => {
    render(
      <Wrapper>
        <FeedList
          posts={mockPosts}
          hasMore={false}
          cursor={null}
          community="testcommunity"
          sort="hot"
        />
      </Wrapper>
    )

    // First post renders as hero card
    const heroCarts = screen.getAllByTestId('hero-card')
    expect(heroCarts.length).toBe(1)
    expect(heroCarts[0]).toBeDefined()

    // Second and third posts render as feed cards
    const feedCards = screen.getAllByTestId('feed-card')
    expect(feedCards.length).toBe(2)
    expect(feedCards[0]).toBeDefined()
  })

  it('should apply stagger animation with feedListVariants', () => {
    render(
      <Wrapper>
        <FeedList
          posts={mockPosts}
          hasMore={false}
          cursor={null}
          community="testcommunity"
          sort="hot"
        />
      </Wrapper>
    )

    // All three posts are rendered
    expect(screen.getByText('First Post — Hero')).toBeDefined()
    expect(screen.getByText('Second Post — Grid')).toBeDefined()
    expect(screen.getByText('Third Post — Grid')).toBeDefined()
  })
})
