import { Separator } from '@/components/ui/separator'
import { Button } from '@/components/ui/button'
import Link from 'next/link'

export default function HomePage() {
  return (
    <main className="min-h-screen flex items-center justify-center px-4">
      <div className="max-w-[640px] w-full mx-auto text-center py-16">
        {/* Editorial masthead */}
        <Separator className="mb-6" />
        <h1 className="text-display font-display text-foreground tracking-tight mb-2">
          The Daily Discourse
        </h1>
        <Separator className="mt-6 mb-8" />

        {/* Subheadline */}
        <p className="text-body italic text-muted-foreground mb-12">
          The news, as it happens. From communities that know.
        </p>

        {/* CTA buttons */}
        <div className="flex gap-4 justify-center">
          <Button asChild size="lg" className="font-label">
            <Link href="/r">Explore Communities</Link>
          </Button>
          <Button asChild variant="outline" size="lg" className="font-label">
            <Link href="/login">Sign In</Link>
          </Button>
        </div>
      </div>
    </main>
  )
}
