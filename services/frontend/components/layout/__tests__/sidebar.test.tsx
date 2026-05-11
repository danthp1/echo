import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { Sidebar } from '../sidebar'

describe('Sidebar', () => {
  it('renders Home nav link', () => {
    render(<Sidebar />)
    expect(screen.getByRole('link', { name: /home/i })).toBeInTheDocument()
  })

  it('renders Popular nav link', () => {
    render(<Sidebar />)
    expect(screen.getByRole('link', { name: /popular/i })).toBeInTheDocument()
  })

  it('renders All nav link', () => {
    render(<Sidebar />)
    expect(screen.getByRole('link', { name: /all/i })).toBeInTheDocument()
  })
})
