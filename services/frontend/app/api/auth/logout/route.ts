import { cookies } from 'next/headers'
import { NextResponse } from 'next/server'

const BACKEND_URL = process.env.BACKEND_URL ?? 'http://traefik'

/**
 * Logout Route Handler — calls backend to invalidate token, clears session cookie.
 */
export async function POST(_request: Request) {
  const cookieStore = await cookies()
  const token = cookieStore.get('session')?.value

  // Notify backend to invalidate the token (best-effort)
  if (token) {
    try {
      await fetch(`${BACKEND_URL}/api/auth/logout`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
      })
    } catch {
      // Backend unreachable — still clear the cookie client-side
    }
  }

  // Clear the session cookie regardless of backend response
  cookieStore.delete('session')

  return NextResponse.json({ success: true })
}
