import type { Metadata } from 'next'
import Link from 'next/link'
import { Settings } from 'lucide-react'
import { EditorialRule } from '@/components/ui/editorial-rule'
import { Button } from '@/components/ui/button'

export const metadata: Metadata = {
  title: 'Settings — The Daily Discourse',
  description: 'Manage your account settings and preferences.',
}

export default function SettingsPage() {
  return (
    <main className="bg-background min-h-screen py-[var(--space-2xl)]">
      <div className="max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)]">
        <EditorialRule label="Settings" />

        <div className="mt-[var(--space-xl)]">
          <h1 className="text-headline font-display font-bold text-foreground mb-[var(--space-lg)]">
            Account Settings
          </h1>

          {/* Placeholder settings sections */}
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-[var(--space-xl)]">
            {/* Main settings area */}
            <div className="lg:col-span-8 space-y-[var(--space-lg)]">
              {/* Profile */}
              <section className="bg-card border border-border rounded-[var(--radius)] p-[var(--space-lg)]">
                <div className="flex items-center gap-3 mb-[var(--space-md)]">
                  <Settings className="h-5 w-5 text-muted-foreground" aria-hidden="true" />
                  <h2 className="text-heading font-display font-semibold text-foreground">
                    Profile
                  </h2>
                </div>
                <p className="text-body text-muted-foreground mb-[var(--space-md)]">
                  Update your display name, bio, and profile preferences.
                </p>
                <p className="text-label-caps text-primary uppercase tracking-widest">
                  Coming Soon
                </p>
              </section>

              {/* Notifications */}
              <section className="bg-card border border-border rounded-[var(--radius)] p-[var(--space-lg)]">
                <h2 className="text-heading font-display font-semibold text-foreground mb-[var(--space-md)]">
                  Notifications
                </h2>
                <p className="text-body text-muted-foreground mb-[var(--space-md)]">
                  Configure email and in-app notification preferences.
                </p>
                <p className="text-label-caps text-primary uppercase tracking-widest">
                  Coming Soon
                </p>
              </section>

              {/* Privacy */}
              <section className="bg-card border border-border rounded-[var(--radius)] p-[var(--space-lg)]">
                <h2 className="text-heading font-display font-semibold text-foreground mb-[var(--space-md)]">
                  Privacy &amp; Security
                </h2>
                <p className="text-body text-muted-foreground mb-[var(--space-md)]">
                  Manage your password, connected accounts, and data preferences.
                </p>
                <p className="text-label-caps text-primary uppercase tracking-widest">
                  Coming Soon
                </p>
              </section>
            </div>

            {/* Sidebar */}
            <aside className="lg:col-span-4">
              <div className="bg-card border border-border rounded-[var(--radius)] p-[var(--space-lg)]">
                <h2 className="text-label font-bold text-foreground uppercase tracking-wide mb-[var(--space-md)]">
                  Quick Links
                </h2>
                <ul className="space-y-2 text-label">
                  <li>
                    <Link
                      href="/inbox"
                      className="text-muted-foreground hover:text-foreground transition-colors"
                    >
                      Inbox
                    </Link>
                  </li>
                  <li>
                    <Link
                      href="/r"
                      className="text-muted-foreground hover:text-foreground transition-colors"
                    >
                      Communities
                    </Link>
                  </li>
                </ul>
                <div className="mt-[var(--space-lg)] pt-[var(--space-md)] border-t border-border">
                  <Button asChild variant="outline" className="w-full">
                    <Link href="/">Back to Home</Link>
                  </Button>
                </div>
              </div>
            </aside>
          </div>
        </div>
      </div>
    </main>
  )
}
