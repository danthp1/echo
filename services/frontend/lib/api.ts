/**
 * BFF API client — all requests go through the Next.js Route Handler proxy
 * at /api/* which injects the HttpOnly session cookie server-side.
 */

const BASE = '/api'

export async function apiFetch<T>(
  path: string,
  options?: RequestInit
): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  })
  if (!res.ok) {
    const body = await res.text().catch(() => '')
    throw new Error(`API ${options?.method ?? 'GET'} ${path} failed: ${res.status} ${body}`)
  }
  return res.json() as Promise<T>
}

export function apiGet<T>(path: string, options?: RequestInit): Promise<T> {
  return apiFetch<T>(path, { ...options, method: 'GET' })
}

export function apiPost<T>(
  path: string,
  body: unknown,
  options?: RequestInit
): Promise<T> {
  return apiFetch<T>(path, {
    ...options,
    method: 'POST',
    body: JSON.stringify(body),
  })
}

export function apiDelete<T>(path: string, options?: RequestInit): Promise<T> {
  return apiFetch<T>(path, { ...options, method: 'DELETE' })
}
