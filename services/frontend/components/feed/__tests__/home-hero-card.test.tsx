import { describe, it } from 'vitest'

// Tests for HomeHeroCard — covers UI-FEED-01
// Component created in Plan 11-01 Task 1
describe('HomeHeroCard', () => {
  it.todo('renders large image when post.imageUrl is set')
  it.todo('renders category pill with community name capitalized')
  it.todo('renders read-time label computed from post.body word count')
  it.todo('renders Playfair Display title as a link to /r/{community}/comments/{id}')
  it.todo('renders excerpt from post.body sliced to 200 chars')
  it.todo('renders author avatar and name as "u/{post.author}"')
  it.todo('renders image placeholder div when post.imageUrl is absent')
  it.todo('renders bookmark button with aria-label "Bookmark post"')
})
