import { backend } from '@/lib/server'

async function serve(
  req: Request,
  ctx: { params: Promise<{ key: string[] }> },
) {
  const key = (await ctx.params).key.join('/')
  if (
    !/^(brand|portfolio)\/[a-f0-9-]{36}\.(jpg|jpeg|png|webp|mp4|webm)$/.test(
      key,
    )
  )
    return new Response(null, { status: 404 })
  const prefix = (process.env.ELORA_MEDIA_PATH || '/media').replace(/\/$/, '')
  const requestHeaders = new Headers({ 'Accept-Encoding': 'identity' })
  for (const key of ['range', 'if-range', 'if-none-match', 'if-modified-since']) {
    const value = req.headers.get(key)
    if (value) requestHeaders.set(key, value)
  }
  try {
    const res = await fetch(`${backend}${prefix}/${key}`, {
      method: req.method,
      headers: requestHeaders,
      cache: 'no-store',
      redirect: 'error',
      signal: req.signal,
    })
    const headers = new Headers({ 'X-Content-Type-Options': 'nosniff' })
    for (const key of [
      'content-type',
      'content-range',
      'accept-ranges',
      'cache-control',
      'etag',
      'last-modified',
    ]) {
      const value = res.headers.get(key)
      if (value) headers.set(key, value)
    }
    // Fetch can decode encoded bodies, so only reuse a length for identity transfers.
    if (!res.headers.has('content-encoding') && res.headers.has('content-length')) {
      headers.set('content-length', res.headers.get('content-length')!)
    }
    return new Response(res.body, { status: res.status, headers })
  } catch {
    return new Response(null, { status: 502 })
  }
}

export { serve as GET, serve as HEAD }
