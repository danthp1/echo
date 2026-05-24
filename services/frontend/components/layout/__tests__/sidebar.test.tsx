import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Sidebar } from '../sidebar'

function renderWithQuery(ui: React.ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>)
}

describe('Sidebar', () => {
  it('renders Home nav link', () => {
    renderWithQuery(<Sidebar />)
    expect(screen.getByRole('link', { name: /home/i })).toBeInTheDocument()
  })

  it('renders Popular nav link', () => {
    renderWithQuery(<Sidebar />)
    expect(screen.getByRole('link', { name: /popular/i })).toBeInTheDocument()
  })

  it('renders All nav link', () => {
    renderWithQuery(<Sidebar />)
    expect(screen.getByRole('link', { name: /all/i })).toBeInTheDocument()
  })
})
