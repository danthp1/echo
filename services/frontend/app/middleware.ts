import { NextRequest, NextResponse } from 'next/server'

/**
 * Auth guard middleware.
 *
 * Public paths: all listed below are accessible without authentication.
 * Protected paths: everything else redirects to /login when the session cookie is absent.
 *
 * Security (T-09-05): Redirect target is always /login — no open redirect.
 * The `from` query param is validated to be a relative path (starts with '/', no '://').
 *
 * Security (CR-01): API paths use exact matching (not prefix) to prevent path-prefix
 * collision attacks where /api/users/me/settings would be treated as public because
 * it starts with /api/users.
 */

// Paths matched by prefix (truly public subtrees)
// Note: '/' is NOT included here — it would match every path.
// The homepage exact match is handled via PUBLIC_PAGE_EXACT below.
const PUBLIC_PATH_PREFIXES = ['/login', '/register', '/r/', '/u/', '/search']

// Page routes matched exactly
const PUBLIC_PAGE_EXACT = new Set(['/', '/login', '/register', '/search', '/r'])

// API paths matched exactly — only these specific endpoints are public, not their subtrees
const PUBLIC_API_EXACT = new Set([
  '/api/auth/login',
  '/api/auth/register',
  '/api/auth/logout',
  '/api/search',
  '/api/users',
  '/api/communities',
])

export function middleware(request: NextRequest) {
  const token = request.cookies.get('session')?.value
  const path = request.nextUrl.pathname

  const isPublic =
    PUBLIC_PAGE_EXACT.has(path) ||
    PUBLIC_PATH_PREFIXES.some((p) => path.startsWith(p)) ||
    PUBLIC_API_EXACT.has(path)

  if (!isPublic && !token) {
    // T-09-05: Open redirect mitigation — only pass relative paths as `from` param.
    // Absolute URLs (containing '://') are rejected entirely.
    const loginUrl = new URL('/login', request.url)
    if (path.startsWith('/') && !path.includes('://')) {
      loginUrl.searchParams.set('from', encodeURIComponent(path))
    }
    return NextResponse.redirect(loginUrl)
  }

  return NextResponse.next()
}

export const config = {
  matcher: ['/((?!_next/static|_next/image|favicon.ico).*)'],
}
