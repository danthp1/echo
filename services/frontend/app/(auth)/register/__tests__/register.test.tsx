import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import RegisterPage from '../page'

describe('RegisterPage', () => {
  it('renders username input', () => {
    render(<RegisterPage />)
    expect(screen.getByLabelText(/username/i)).toBeInTheDocument()
  })

  it('renders email input', () => {
    render(<RegisterPage />)
    expect(screen.getByLabelText(/email/i)).toBeInTheDocument()
  })

  it('renders password input', () => {
    render(<RegisterPage />)
    expect(screen.getByLabelText(/password/i)).toBeInTheDocument()
  })

  it('renders Create Account button', () => {
    render(<RegisterPage />)
    expect(screen.getByRole('button', { name: /create account/i })).toBeInTheDocument()
  })
})
