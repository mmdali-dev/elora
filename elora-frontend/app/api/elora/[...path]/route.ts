import { NextRequest, NextResponse } from 'next/server'
import { portfolioPageSize, validID, type Many, type Media } from '@/lib/types'
import { backend, sessionCookie } from '@/lib/server'

const allowed = new Set([
  'POST auth/login',
  'POST auth/register',
  'POST logout',
  'PATCH me/profile',
  'PUT me/brand-image',
  'DELETE me/brand-image',
  'POST me/portfolio',
])
const noStore = { 'Cache-Control': 'no-store' }
const fail = (status: number) =>
  NextResponse.json(
    { error: { message: 'Request failed' } },
    { status, headers: noStore },
  )

async function mutate(
  req: NextRequest,
  ctx: { params: Promise<{ path: string[] }> },
) {
  const parts = (await ctx.params).path
  const path = parts.join('/')
  const portfolioDelete = req.method === 'DELETE' && parts.length === 3 &&
    parts[0] === 'me' && parts[1] === 'portfolio' && validID(parts[2])
  if (!portfolioDelete && !allowed.has(`${req.method} ${path}`)) return fail(404)
  // Reject cross-origin writes (including multipart forms) before reading any body.
  const origin = req.headers.get('origin')
  const proto =
    req.headers.get('x-forwarded-proto')?.split(',')[0]?.trim() ||
    req.nextUrl.protocol.replace(':', '')
  const host =
    req.headers.get('x-forwarded-host')?.split(',')[0]?.trim() ||
    req.headers.get('host')
  const expected = `${proto}://${host}`
  if (origin !== expected) return fail(403)
  if (path === 'logout') {
    const out = new NextResponse(null, { status: 204, headers: noStore })
    out.cookies.delete(sessionCookie)
    return out
  }
  const auth = path.startsWith('auth/')
  const jwt = req.cookies.get(sessionCookie)?.value
  if (!auth && !jwt) return fail(401)
  const headers = new Headers()
  if (!auth) headers.set('Authorization', `Bearer ${jwt}`)
  for (const key of ['content-type', 'content-length']) {
    const v = req.headers.get(key)
    if (v) headers.set(key, v)
  }
  try {
    if (portfolioDelete) {
      // Resolve only on the displayed private page. Never guess a row ID or forward
      // a delete to a legacy API that only reports asset IDs.
      const asset = req.nextUrl.searchParams.get('asset') || ''
      const page = req.nextUrl.searchParams.get('page') || ''
      if (!validID(asset) || !validID(page) || Number(page) > 1000000) return fail(400)
      const list = await fetch(`${backend}/api/v1/me/portfolio?page=${page}&limit=${portfolioPageSize}`, {
        headers: { Authorization: `Bearer ${jwt}` }, redirect: 'error', cache: 'no-store',
        signal: AbortSignal.any([req.signal, AbortSignal.timeout(15000)]),
      })
      if (!list.ok) {
        const out = fail(list.status)
        if (list.status === 401) out.cookies.delete(sessionCookie)
        return out
      }
      const { data }: Many<Media> = await list.json()
      if (!data.some((m) => m.id === Number(asset) && m.portfolio_media_id === Number(parts[2]))) {
        return fail(409)
      }
    }
    // Stream multipart bodies; there is no Server Action payload cap or base64 copy.
    const init: RequestInit & { duplex: 'half' } = {
      method: req.method,
      body: req.body,
      duplex: 'half',
      headers,
      cache: 'no-store',
      redirect: 'error',
      signal: AbortSignal.any([req.signal, AbortSignal.timeout(120000)]),
    }
    const res = await fetch(`${backend}/api/v1/${path}`, init)
    if (auth && res.ok) {
      const { data } = await res.json()
      if (!data?.access_token || !Number.isFinite(Date.parse(data.expires_at)))
        return fail(502)
      const out = new NextResponse(null, { status: 204, headers: noStore })
      out.cookies.set(sessionCookie, data.access_token, {
        httpOnly: true,
        sameSite: 'lax',
        secure: process.env.NODE_ENV === 'production',
        expires: new Date(data.expires_at),
        path: '/',
      })
      return out
    }
    const out = new NextResponse(res.status === 204 ? null : res.body, {
      status: res.status,
      headers: { ...noStore, 'Content-Type': 'application/json' },
    })
    const retry = res.headers.get('retry-after')
    if (retry) out.headers.set('Retry-After', retry)
    if (!auth && res.status === 401) out.cookies.delete(sessionCookie)
    return out
  } catch {
    return fail(502)
  }
}
export { mutate as POST, mutate as PUT, mutate as PATCH, mutate as DELETE }
