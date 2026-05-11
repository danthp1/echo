/**
 * Auth utilities for the frontend.
 * Session management is done via HttpOnly cookies — the access token
 * is never exposed in client-side JavaScript.
 *
 * Server-side (Server Components + Route Handlers): use getSession() / getSessionToken().
 * Client-side: call /api/auth/me to get user identity.
 *
 * IMPORTANT: getSession() and getSessionToken() are server-only (they use next/headers).
 * Never import them in 'use client' components.
 */

import { cookies } from 'next/headers'

export type User = {
  id: string
  username: string
  email: string
  created_at: string
}

/** Session cookie name (matches the Route Handler that sets it) */
export const SESSION_COOKIE_NAME = 'session'

/**
 * Server-side: Returns the raw JWT value from the session cookie, or null if not present.
 * Does NOT validate the JWT — validation happens at Traefik.
 */
export async function getSession(): Promise<string | null> {
  const cookieStore = await cookies()
  return cookieStore.get(SESSION_COOKIE_NAME)?.value ?? null
}

/**
 * Server-side: Extract the session token from the Next.js request cookies.
 * Returns undefined if not authenticated. Alias for getSession().
 */
export async function getSessionToken(): Promise<string | undefined> {
  return (await getSession()) ?? undefined
}

/**
 * Server-side: Returns true if a session cookie exists (user is authenticated).
 */
export async function isAuthenticated(): Promise<boolean> {
  return (await getSession()) !== null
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
