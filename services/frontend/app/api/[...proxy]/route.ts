import { cookies } from 'next/headers'
import { NextRequest, NextResponse } from 'next/server'

const BACKEND_URL = process.env.BACKEND_URL ?? 'http://traefik'

/**
 * BFF wildcard proxy: reads HttpOnly session cookie, attaches Bearer token,
 * forwards request to Traefik backend.
 *
 * Security:
 * - T-09-03: Path traversal mitigation — validates segments[0] === 'api' before forwarding
 * - T-09-04: SSRF prevention — BACKEND_URL is a server-side env var, never user-supplied
 * - T-09-02: JWT never leaked — raw token only used as Authorization header, not returned
 */
async function proxyRequest(request: NextRequest, segments: string[]) {
  // T-09-03: Path traversal mitigation — reject any request not targeting /api/*
  if (!segments || segments.length === 0 || segments[0] !== 'api') {
    return new NextResponse(
      JSON.stringify({ error: 'Only /api/* paths may be proxied.' }),
      { status: 400, headers: { 'Content-Type': 'application/json' } }
    )
  }

  const cookieStore = await cookies()
  const token = cookieStore.get('session')?.value

  const backendPath = '/' + segments.join('/')
  const search = request.nextUrl.search
  const url = `${BACKEND_URL}${backendPath}${search}`

  const headers: HeadersInit = {
    'Content-Type': request.headers.get('Content-Type') ?? 'application/json',
  }

  // Attach Authorization Bearer from HttpOnly cookie (T-09-02: browser never sees raw JWT)
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const body =
    request.method !== 'GET' && request.method !== 'HEAD'
      ? await request.arrayBuffer()
      : undefined

  const response = await fetch(url, {
    method: request.method,
    headers,
    body,
  })

  // WR-03: Forward all safe response headers rather than only Content-Type.
  // Discarding other headers silently broke: pagination cursors, cache-control,
  // Location headers on 3xx redirects, and tracing/debug headers.
  const HOP_BY_HOP = new Set([
    'transfer-encoding',
    'connection',
    'keep-alive',
    'set-cookie',
    'proxy-authenticate',
    'proxy-authorization',
    'te',
    'trailers',
    'upgrade',
  ])
  const forwardHeaders = new Headers()
  response.headers.forEach((value, key) => {
    if (!HOP_BY_HOP.has(key.toLowerCase())) {
      forwardHeaders.set(key, value)
    }
  })
  // Ensure Content-Type is always present
  if (!forwardHeaders.has('content-type')) {
    forwardHeaders.set('Content-Type', 'application/json')
  }

  return new NextResponse(response.body, {
    status: response.status,
    headers: forwardHeaders,
  })
}

export async function GET(
  request: NextRequest,
  { params }: { params: Promise<{ proxy: string[] }> }
) {
  const { proxy } = await params
  return proxyRequest(request, proxy)
}

export async function POST(
  request: NextRequest,
  { params }: { params: Promise<{ proxy: string[] }> }
) {
  const { proxy } = await params
  return proxyRequest(request, proxy)
}

export async function PUT(
  request: NextRequest,
  { params }: { params: Promise<{ proxy: string[] }> }
) {
  const { proxy } = await params
  return proxyRequest(request, proxy)
}

export async function DELETE(
  request: NextRequest,
  { params }: { params: Promise<{ proxy: string[] }> }
) {
  const { proxy } = await params
  return proxyRequest(request, proxy)
}

export async function PATCH(
  request: NextRequest,
  { params }: { params: Promise<{ proxy: string[] }> }
) {
  const { proxy } = await params
  return proxyRequest(request, proxy)
}
