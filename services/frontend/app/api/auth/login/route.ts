import { cookies } from 'next/headers'
import { NextResponse } from 'next/server'

const BACKEND_URL = process.env.BACKEND_URL ?? 'http://traefik'

/**
 * Login Route Handler — calls backend auth service, sets HttpOnly session cookie.
 *
 * Security:
 * - T-09-02: access_token is NEVER returned to the browser; only { user } is sent back.
 * - T-09-01: sameSite: 'lax' prevents CSRF cross-origin form posts.
 */
export async function POST(request: Request) {
  const body = await request.json()

  const backendRes = await fetch(`${BACKEND_URL}/api/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })

  if (!backendRes.ok) {
    // Return generic error to avoid leaking credential details
    return NextResponse.json(
      { error: 'Email or password is incorrect.' },
      { status: backendRes.status }
    )
  }

  const data = await backendRes.json()
  const { access_token, user } = data

  const cookieStore = await cookies()
  cookieStore.set('session', access_token, {
    httpOnly: true,
    secure: process.env.NODE_ENV === 'production',
    sameSite: 'lax',
    maxAge: 60 * 60 * 24 * 7, // 7 days — matches refresh token TTL
    path: '/',
  })

  // T-09-02: Never return access_token — return only sanitized user object
  return NextResponse.json({ user })
}
