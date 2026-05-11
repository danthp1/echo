import { NextResponse } from 'next/server'

/**
 * Health check endpoint for Kubernetes liveness/readiness probes.
 *
 * WR-05: The homepage (/) renders static HTML even when BACKEND_URL is unreachable,
 * giving a false-positive "ready" signal. This endpoint is used by k8s probes instead.
 * Returns 200 { status: 'ok' } when the Next.js process is alive and accepting requests.
 */
export function GET() {
  return NextResponse.json({ status: 'ok' })
}
