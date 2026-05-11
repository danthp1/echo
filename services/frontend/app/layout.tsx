import type { Metadata } from 'next'
import { Playfair_Display, Hanken_Grotesk } from 'next/font/google'
import './globals.css'
import { Providers } from '@/components/providers'
import { Sidebar } from '@/components/layout/sidebar'
import { BottomNav } from '@/components/layout/bottom-nav'

const playfairDisplay = Playfair_Display({
  subsets: ['latin'],
  variable: '--font-playfair',
  display: 'swap',
  weight: ['400', '700'],
  style: ['normal', 'italic'],
})

const hankenGrotesk = Hanken_Grotesk({
  subsets: ['latin'],
  variable: '--font-hanken',
  display: 'swap',
  weight: ['400'],
})

export const metadata: Metadata = {
  title: 'Editorial Echo',
  description: 'Soft Precision News — a curated editorial community',
}

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode
}>) {
  return (
    <html
      lang="en"
      className={`${playfairDisplay.variable} ${hankenGrotesk.variable}`}
    >
      <body className="bg-background text-foreground font-sans antialiased">
        <Providers>
          <Sidebar className="hidden md:flex" />
          <BottomNav className="md:hidden" />
          <main className="md:pl-[var(--sidebar-width)] pb-[var(--bottom-nav-height)] md:pb-0">
            {children}
          </main>
        </Providers>
      </body>
    </html>
  )
}
