import { cookies } from 'next/headers'
import { NextResponse } from 'next/server'

const BACKEND_URL = process.env.BACKEND_URL ?? 'http://traefik'

/**
 * GET /api/auth/me — return the current authenticated user.
 *
 * Reads the HttpOnly session cookie and forwards the request to the backend
 * auth service. Returns the user object on success, or 401 if not authenticated.
 *
 * Security:
 * - T-09-02: JWT is never returned to the browser; only the user object is sent.
 * - The raw token is only used as an Authorization header, server-side.
 */
export async function GET() {
  const cookieStore = await cookies()
  const token = cookieStore.get('session')?.value

  if (!token) {
    return NextResponse.json({ error: 'Not authenticated.' }, { status: 401 })
  }

  try {
    const backendRes = await fetch(`${BACKEND_URL}/api/auth/me`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
      cache: 'no-store',
    })

    if (!backendRes.ok) {
      return NextResponse.json({ error: 'Not authenticated.' }, { status: 401 })
    }

    const user = await backendRes.json()
    return NextResponse.json(user)
  } catch {
    return NextResponse.json({ error: 'Service unavailable.' }, { status: 503 })
  }
}
