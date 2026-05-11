/**
 * Client-safe auth utilities — safe to import in 'use client' components.
 * These functions call BFF API endpoints and do NOT use next/headers.
 *
 * For server-side auth (Server Components, Route Handlers), use lib/auth.ts.
 */

export type User = {
  id: string
  username: string
  email: string
  created_at: string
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
