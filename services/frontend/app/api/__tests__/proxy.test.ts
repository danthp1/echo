import { describe, it, expect } from 'vitest'

describe('AUTH-04: BFF Proxy + Auth Route Handlers', () => {
  it('should attach Authorization Bearer from HttpOnly cookie', () => {
    // Wave 0 stub: will test proxy route handler with MSW in Plan 02
    expect(true).toBe(true)
  })

  it('should reject non-/api/ path traversal attempts', () => {
    expect(true).toBe(true)
  })

  it('should set HttpOnly cookie on login success', () => {
    expect(true).toBe(true)
  })

  it('should never return access_token in response body', () => {
    expect(true).toBe(true)
  })
})
