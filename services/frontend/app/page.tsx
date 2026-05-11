import { Separator } from '@/components/ui/separator'
import { Button } from '@/components/ui/button'
import { EditorialRule } from '@/components/ui/editorial-rule'
import Link from 'next/link'

// Static editorial front page — no API calls needed.
// Sells the midcentury editorial brand with magazine-like structure.

const TRENDING_ITEMS = [
  { number: '01', title: 'The Architecture of Slow Journalism', community: 'r/longform' },
  { number: '02', title: 'Mid-Century Fonts & Their Digital Revival', community: 'r/typography' },
  { number: '03', title: 'Why Print Culture Still Shapes Digital UX', community: 'r/design' },
  { number: '04', title: 'The Grid System: From Newspapers to Web', community: 'r/webdesign' },
]

const CURATED_ITEMS = [
  {
    category: 'Culture',
    headline: 'Rediscovering the Editorial Voice in the Age of Algorithms',
    excerpt: 'How curated publications are reclaiming depth over velocity in the attention economy.',
  },
  {
    category: 'Technology',
    headline: 'The Return of the Personal Web: Craft Over Consumption',
    excerpt: 'Makers and writers are turning away from platforms to build deliberate digital spaces.',
  },
  {
    category: 'Society',
    headline: 'Community as Medium: The New Public Square',
    excerpt: 'When forums become the town hall, who sets the editorial agenda?',
  },
]

function getEditorialDate() {
  const now = new Date()
  const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
  const months = [
    'January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December',
  ]
  return `${weekdays[now.getDay()]}, ${months[now.getMonth()]} ${now.getDate()}`
}

export default function HomePage() {
  const dateLabel = getEditorialDate()

  return (
    <main
      className="min-h-screen"
      style={{ paddingTop: 'var(--space-2xl)', paddingBottom: 'var(--space-2xl)' }}
    >
      <div
        className="mx-auto"
        style={{
          maxWidth: 'var(--page-max-width)',
          paddingLeft: 'var(--space-md)',
          paddingRight: 'var(--space-md)',
        }}
      >
        {/* ── Masthead ──────────────────────────────────────────────────────── */}
        <section className="text-center" style={{ marginBottom: 'var(--space-2xl)' }}>
          <Separator style={{ marginBottom: 'var(--space-lg)' }} />
          <h1 className="text-display font-display text-foreground tracking-tight" style={{ marginBottom: 'var(--space-xs)' }}>
            The Daily Discourse
          </h1>
          <p className="text-label-caps text-muted-foreground uppercase tracking-widest" style={{ marginBottom: 'var(--space-lg)' }}>
            Curated insights for the modern intellect. {dateLabel}.
          </p>
          <Separator />
        </section>

        {/* ── Featured + Trending ───────────────────────────────────────────── */}
        <section
          className="grid grid-cols-1 lg:grid-cols-12"
          style={{ gap: 'var(--space-xl)', marginBottom: 'var(--space-2xl)' }}
        >
          {/* Featured hero — 8 cols */}
          <div className="lg:col-span-8">
            <div
              className="bg-card border border-border"
              style={{ borderRadius: 'var(--radius)', overflow: 'hidden' }}
            >
              {/* Hero image placeholder */}
              <div
                className="w-full bg-muted"
                style={{ aspectRatio: '16/9' }}
                aria-hidden="true"
              />
              <div style={{ padding: 'var(--space-lg)' }}>
                <p className="text-label-caps text-primary uppercase tracking-widest" style={{ marginBottom: 'var(--space-xs)' }}>
                  Featured
                </p>
                <h2
                  className="text-heading font-display font-bold text-foreground"
                  style={{ marginBottom: 'var(--space-sm)' }}
                >
                  A New Era of Community-Driven Discourse
                </h2>
                <p
                  className="text-body text-muted-foreground"
                  style={{ marginBottom: 'var(--space-md)' }}
                >
                  In an age of algorithmic feeds and engagement metrics, a different kind of
                  conversation is emerging — one defined by depth, craft, and community.
                  Explore the communities shaping tomorrow&rsquo;s ideas today.
                </p>
                <p className="text-label text-muted-foreground" style={{ marginBottom: 'var(--space-md)' }}>
                  By The Editors &middot; The Daily Discourse
                </p>
                <Link
                  href="/r"
                  className="text-label text-primary font-medium hover:underline underline-offset-2 transition-colors"
                >
                  Explore the feed &rarr;
                </Link>
              </div>
            </div>
          </div>

          {/* Trending sidebar — 4 cols */}
          <div className="lg:col-span-4">
            <div
              className="bg-card border border-border h-full"
              style={{ borderRadius: 'var(--radius)', padding: 'var(--space-lg)' }}
            >
              <p
                className="text-label-caps uppercase tracking-widest text-muted-foreground"
                style={{ marginBottom: 'var(--space-lg)' }}
              >
                Trending
              </p>
              <div className="flex flex-col" style={{ gap: 'var(--space-lg)' }}>
                {TRENDING_ITEMS.map((item) => (
                  <div key={item.number}>
                    <p className="text-heading font-display text-primary leading-none" style={{ marginBottom: 'var(--space-xs)' }}>
                      {item.number}
                    </p>
                    <p className="text-body font-medium text-foreground" style={{ marginBottom: '2px' }}>
                      {item.title}
                    </p>
                    <p className="text-label text-muted-foreground">{item.community}</p>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </section>

        {/* ── Curated Signals ───────────────────────────────────────────────── */}
        <section style={{ marginBottom: 'var(--space-2xl)' }}>
          <EditorialRule label="Curated Signals" />
          <div
            className="grid grid-cols-1 md:grid-cols-3"
            style={{ gap: 'var(--space-lg)', marginTop: 'var(--space-lg)' }}
          >
            {CURATED_ITEMS.map((item) => (
              <div
                key={item.category}
                className="bg-card border border-border"
                style={{ borderRadius: 'var(--radius)', padding: 'var(--space-md)' }}
              >
                <p
                  className="text-label-caps text-primary uppercase"
                  style={{ marginBottom: 'var(--space-xs)' }}
                >
                  {item.category}
                </p>
                <p
                  className="text-body font-display font-bold text-foreground"
                  style={{ marginBottom: 'var(--space-xs)' }}
                >
                  {item.headline}
                </p>
                <p className="text-label text-muted-foreground">{item.excerpt}</p>
              </div>
            ))}
          </div>
        </section>

        {/* ── Bottom CTA ────────────────────────────────────────────────────── */}
        <section className="text-center">
          <EditorialRule />
          <h2
            className="text-headline font-display text-foreground"
            style={{ margin: 'var(--space-xl) 0 var(--space-lg)' }}
          >
            Join the conversation
          </h2>
          <div className="flex gap-4 justify-center flex-wrap">
            <Button asChild size="lg">
              <Link href="/r">Explore Communities</Link>
            </Button>
            <Button asChild variant="outline" size="lg">
              <Link href="/login">Sign In</Link>
            </Button>
          </div>
        </section>
      </div>
    </main>
  )
}
