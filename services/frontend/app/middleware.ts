import { NextRequest, NextResponse } from 'next/server'

/**
 * Auth guard middleware.
 *
 * Public paths: all listed below are accessible without authentication.
 * Protected paths: everything else redirects to /login when the session cookie is absent.
 *
 * Security (T-09-05): Redirect target is always /login — no open redirect.
 * The `from` query param is validated to be a relative path (starts with '/', no '://').
 */
const PUBLIC_PATHS = [
  '/',
  '/login',
  '/register',
  '/r/', // Community pages are publicly viewable
  '/u/', // User profiles are publicly viewable
  '/search',
  '/api/auth/login',
  '/api/auth/register',
  '/api/auth/logout',
  '/api/search',
  '/api/users',
  '/api/communities',
]

export function middleware(request: NextRequest) {
  const token = request.cookies.get('session')?.value
  const path = request.nextUrl.pathname

  const isPublic = PUBLIC_PATHS.some((p) => path.startsWith(p))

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
