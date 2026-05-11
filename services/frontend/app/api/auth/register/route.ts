import { cookies } from 'next/headers'
import { NextResponse } from 'next/server'

const BACKEND_URL = process.env.BACKEND_URL ?? 'http://traefik'

/**
 * Register Route Handler — calls backend auth service, sets HttpOnly session cookie.
 *
 * Security:
 * - T-09-02: access_token is NEVER returned to the browser; only { user } is sent back.
 * - T-09-01: sameSite: 'lax' prevents CSRF cross-origin form posts.
 */
export async function POST(request: Request) {
  // CR-02: Extract only known fields — do not forward arbitrary client-supplied JSON fields
  const raw = await request.json()
  const { email, password, username } = raw
  if (
    typeof email !== 'string' ||
    typeof password !== 'string' ||
    typeof username !== 'string'
  ) {
    return NextResponse.json({ error: 'Invalid request.' }, { status: 400 })
  }

  const backendRes = await fetch(`${BACKEND_URL}/api/auth/register`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password, username }),
  })

  if (!backendRes.ok) {
    // Return a specific error for email conflicts
    if (backendRes.status === 409) {
      return NextResponse.json(
        { error: 'An account with that email already exists.' },
        { status: 409 }
      )
    }
    return NextResponse.json(
      { error: 'Registration failed. Please try again.' },
      { status: backendRes.status }
    )
  }

  const data = await backendRes.json()
  const { accessToken, userId } = data

  const cookieStore = await cookies()
  cookieStore.set('session', accessToken, {
    httpOnly: true,
    secure: process.env.NODE_ENV === 'production',
    sameSite: 'lax',
    maxAge: 60 * 60 * 24 * 7, // 7 days — matches refresh token TTL
    path: '/',
  })

  // T-09-02: Never return accessToken — return only sanitized user object
  return NextResponse.json({ user: { id: userId } }, { status: 201 })
}
