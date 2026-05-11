/**
 * Auth utilities for the frontend.
 * Session management is done via HttpOnly cookies — the access token
 * is never exposed in client-side JavaScript.
 *
 * Server-side (Server Components + Route Handlers): read cookie from headers.
 * Client-side: call /api/auth/me to get user identity.
 */

export type User = {
  id: string
  username: string
  email: string
  created_at: string
}

/** Session cookie name (matches the Route Handler that sets it) */
export const SESSION_COOKIE_NAME = 'session_token'

/**
 * Server-side: Extract the session token from the Next.js request cookies.
 * Returns undefined if not authenticated.
 */
export async function getSessionToken(): Promise<string | undefined> {
  // Dynamic import to avoid bundling server-only code in client bundle
  const { cookies } = await import('next/headers')
  const cookieStore = await cookies()
  return cookieStore.get(SESSION_COOKIE_NAME)?.value
}

/**
 * Client-side: Fetch the current user from the BFF /api/auth/me endpoint.
 * Returns null if not authenticated.
 */
export async function getCurrentUser(): Promise<User | null> {
  try {
    const response = await fetch('/api/auth/me', { cache: 'no-store' })
    if (!response.ok) return null
    return response.json()
  } catch {
    return null
  }
}

/**
 * Client-side: Log out by calling the BFF logout endpoint.
 * Clears the HttpOnly session cookie on the server side.
 */
export async function logout(): Promise<void> {
  await fetch('/api/auth/logout', { method: 'POST' })
}
