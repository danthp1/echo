/**
 * Server-side session utilities.
 *
 * These functions read the HttpOnly session cookie and may only be called from:
 * - Route Handlers (app/api/*\/route.ts)
 * - Server Components
 * - Server Actions
 *
 * NEVER import this module in a 'use client' component.
 * The cookies() function from next/headers is a server-only API and will
 * throw at runtime if called on the client (RESEARCH.md Pitfall 4).
 */

import { cookies } from 'next/headers'

/**
 * Returns the raw JWT value from the session cookie, or null if not present.
 */
export async function getSession(): Promise<string | null> {
  const cookieStore = await cookies()
  return cookieStore.get('session')?.value ?? null
}

/**
 * Returns true if a session cookie exists (user is authenticated).
 * Does NOT validate the JWT — validation happens at Traefik.
 */
export async function isAuthenticated(): Promise<boolean> {
  return (await getSession()) !== null
}
