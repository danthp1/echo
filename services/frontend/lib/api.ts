/**
 * API client utilities for the BFF proxy.
 * All requests go through the Next.js Route Handler BFF proxy at /api/[...proxy],
 * which injects the Authorization Bearer token from the HttpOnly session cookie.
 * The token never appears in client-side JavaScript.
 */

/** Base URL for BFF proxy (relative, same-origin) */
const BFF_BASE = '/api'

/** Backend URL for server-side fetches (Server Components only) */
export const BACKEND_URL = process.env.BACKEND_URL ?? 'http://traefik:80'

type RequestOptions = {
  method?: string
  body?: unknown
  headers?: Record<string, string>
  signal?: AbortSignal
}

/**
 * Client-side fetch through the BFF proxy.
 * Automatically sets Content-Type: application/json for POST/PUT/PATCH.
 */
export async function apiFetch<T = unknown>(
  path: string,
  options: RequestOptions = {}
): Promise<T> {
  const { method = 'GET', body, headers = {}, signal } = options

  const fetchOptions: RequestInit = {
    method,
    headers: {
      ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}),
      ...headers,
    },
    signal,
  }

  if (body !== undefined) {
    fetchOptions.body = JSON.stringify(body)
  }

  const url = path.startsWith('/api') ? path : `${BFF_BASE}${path}`
  const response = await fetch(url, fetchOptions)

  if (!response.ok) {
    const errorText = await response.text().catch(() => response.statusText)
    throw new ApiError(response.status, errorText)
  }

  // Return empty object for 204 No Content
  if (response.status === 204) {
    return {} as T
  }

  return response.json() as Promise<T>
}

/** Convenience wrapper for POST requests */
export async function apiPost<T = unknown>(
  path: string,
  body: unknown,
  options: Omit<RequestOptions, 'method' | 'body'> = {}
): Promise<T> {
  return apiFetch<T>(path, { ...options, method: 'POST', body })
}

/** Convenience wrapper for PUT requests */
export async function apiPut<T = unknown>(
  path: string,
  body: unknown,
  options: Omit<RequestOptions, 'method' | 'body'> = {}
): Promise<T> {
  return apiFetch<T>(path, { ...options, method: 'PUT', body })
}

/** Convenience wrapper for DELETE requests */
export async function apiDelete<T = unknown>(
  path: string,
  options: Omit<RequestOptions, 'method'> = {}
): Promise<T> {
  return apiFetch<T>(path, { ...options, method: 'DELETE' })
}

/** Structured API error with HTTP status code */
export class ApiError extends Error {
  constructor(
    public readonly status: number,
    message: string
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

/**
 * Server-side fetch for Server Components.
 * Reads the session cookie from headers and forwards Authorization header.
 * Call this only in Server Components (not Client Components).
 */
export async function serverFetch<T = unknown>(
  path: string,
  token?: string,
  options: RequestInit = {}
): Promise<T> {
  const url = path.startsWith('http') ? path : `${BACKEND_URL}${path}`

  const response = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(options.headers as Record<string, string> | undefined),
    },
    // Next.js App Router cache semantics — no-store for user-specific data
    cache: options.cache ?? 'no-store',
  })

  if (!response.ok) {
    if (response.status === 404) return null as T
    const errorText = await response.text().catch(() => response.statusText)
    throw new ApiError(response.status, errorText)
  }

  if (response.status === 204) {
    return {} as T
  }

  return response.json() as Promise<T>
}
