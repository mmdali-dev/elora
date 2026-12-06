// Runs against a production build and an isolated HTTP fixture, never the real backend.
import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { createServer } from 'node:http'
import { setTimeout as pause } from 'node:timers/promises'
import test from 'node:test'

const bind = async (server) => {
  server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  return server.address().port
}

function fixture() {
  const secret = 'fixture-only-token'
  const now = new Date().toISOString()
  const category = {
    id: 1,
    slug: 'flowers',
    name: 'Flowers',
    name_local: 'گل‌آرایی آزمایشی',
  }
  const profile = {
    id: 7,
    display_name: 'باغ آزمایشی',
    business_phone: '',
    bio: '',
    categories: [category],
    brand_image: null,
    portfolio_count: 0,
    created_at: now,
    updated_at: now,
  }
  const account = { id: 2, phone: '+989121234567', created_at: now, profile }
  let lastQuery, lastUpload
  const published = []
  let portfolioDeleteCalls = 0
  let legacy = false
  let sequence = 0
  let rejectedProfileCalls = 0
  let mediaMethod
  const server = createServer(async (req, res) => {
    const { pathname, searchParams } = new URL(req.url, 'http://fixture')
    const path = pathname.replace(/^\/api\/v1\//, '')
    const send = (status, payload) => {
      res.writeHead(status, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify(payload))
    }
    const list = (data) => ({
      data,
      meta: {
        page: 1,
        limit: 12,
        total: data.length,
        total_pages: data.length ? 1 : 0,
        has_next: false,
        has_previous: false,
      },
    })
    if (
      path.startsWith('me') &&
      req.headers.authorization !== `Bearer ${secret}`
    )
      return send(401, { error: {} })
    if (path === 'auth/register' || path === 'auth/login') {
      let body = ''
      for await (const chunk of req) body += chunk
      if (JSON.parse(body).password !== 'fixture-password')
        return send(401, { error: {} })
      return send(path === 'auth/register' ? 201 : 200, {
        data: {
          access_token: secret,
          expires_at: new Date(Date.now() + 3600000).toISOString(),
          account,
        },
      })
    }
    if (path === 'me/profile' && req.method === 'PATCH') {
      let body = ''
      for await (const chunk of req) body += chunk
      const patch = JSON.parse(body)
      if ('display_name' in patch) profile.display_name = patch.display_name
      return send(200, { data: profile })
    }
    if (
      (path === 'me/brand-image' && req.method === 'PUT') ||
      (path === 'me/portfolio' && req.method === 'POST')
    ) {
      let body = ''
      for await (const chunk of req) body += chunk
      lastUpload = { body, type: req.headers['content-type'] }
      const brand = path === 'me/brand-image'
      const media = {
        id: brand ? 90 : 10 + sequence, media_type: 'image', mime_type: 'image/png', size: 15,
        ...(!brand && { portfolio_media_id: 9 + sequence++ }),
        url: `/media/${brand ? 'brand' : 'portfolio'}/00000000-0000-0000-0000-000000000000.png`, created_at: now,
      }
      if (brand) profile.brand_image = media
      else {
        published.unshift(media)
        profile.portfolio_count = published.length
      }
      return send(brand ? 200 : 201, { data: brand ? profile : media })
    }
    if (path === 'me/brand-image' && req.method === 'DELETE') return send(204)
    if (path === 'me') return send(200, { data: account })
    if (path.startsWith('profiles/4294967296')) {
      rejectedProfileCalls++
      return send(400, { error: {} })
    }
    if (path === 'profiles/7') return send(200, { data: profile })
    if (path === 'me/portfolio' || path === 'profiles/7/portfolio') {
      const page = Number(searchParams.get('page') || 1)
      const limit = Number(searchParams.get('limit') || 12)
      const result = list(published)
      const items = published.slice((page - 1) * limit, page * limit)
      result.data = items.map(({ portfolio_media_id, ...media }) =>
        path === 'me/portfolio' && !legacy ? { ...media, portfolio_media_id } : media)
      result.meta = { ...result.meta, page, limit, total_pages: Math.ceil(published.length / limit),
        has_previous: page > 1, has_next: page * limit < published.length }
      return send(200, result)
    }
    if (path.startsWith('me/portfolio/') && req.method === 'DELETE') {
      portfolioDeleteCalls++
      const index = published.findIndex(m => m.portfolio_media_id === Number(path.split('/').at(-1)))
      if (index < 0) return send(404)
      published.splice(index, 1)
      profile.portfolio_count = published.length
      return send(204)
    }
    if (path === 'categories') return send(200, { data: [category] })
    if (path === 'profiles/random') {
      const result = list([profile])
      return send(200, {
        ...result,
        meta: { ...result.meta, seed: '42', has_next: true },
      })
    }
    if (path === 'profiles') {
      lastQuery = Object.fromEntries(searchParams)
      return send(200, list([profile]))
    }
    if (pathname.startsWith('/media/portfolio/')) {
      mediaMethod = req.method
      if (req.headers['if-none-match'] === '"fixture"') {
        res.writeHead(304, { ETag: '"fixture"' })
        return res.end()
      }
      if (pathname.endsWith('.webm') || !req.headers.range) {
        res.writeHead(200, { 'Content-Type': 'video/webm', 'Content-Length': '10' })
        return res.end(req.method === 'HEAD' ? undefined : '0123456789')
      }
    }
    if (
      pathname.startsWith('/media/portfolio/') &&
      req.headers.range === 'bytes=0-2'
    ) {
      res.writeHead(206, {
        'Content-Type': 'video/mp4',
        'Content-Range': 'bytes 0-2/10',
      })
      return res.end('abc')
    }
    return send(404, { error: { code: 'NOT_FOUND' } })
  })
  return {
    server,
    profile,
    account,
    category,
    secret,
    query: () => lastQuery,
    upload: () => lastUpload,
    deleteCalls: () => portfolioDeleteCalls,
    legacy: (value) => { legacy = value },
    assetIDs: () => published.map(m => m.id),
    rejectedProfileCalls: () => rejectedProfileCalls,
    mediaMethod: () => mediaMethod,
  }
}

test(
  'production UI and same-origin proxy follow the Go API contract',
  { timeout: 120000 },
  async (t) => {
    const api = fixture()
    const backendPort = await bind(api.server)
    t.after(() => {
      api.server.closeAllConnections()
      api.server.close()
    })
    const probe = createServer()
    const port = await bind(probe)
    await new Promise((resolve) => probe.close(resolve))
    const site = `http://127.0.0.1:${port}`
    const child = spawn(
      process.execPath,
      [
        'node_modules/next/dist/bin/next',
        'start',
        '-H',
        '127.0.0.1',
        '-p',
        String(port),
      ],
      {
        env: {
          ...process.env,
          ELORA_API_ORIGIN: `http://127.0.0.1:${backendPort}`,
          ELORA_MEDIA_PATH: '/media',
          NODE_ENV: 'production',
          NEXT_TELEMETRY_DISABLED: '1',
        },
        stdio: ['ignore', 'pipe', 'pipe'],
      },
    )
    let log = ''
    child.stdout.on('data', (b) => {
      log += b
    })
    child.stderr.on('data', (b) => {
      log += b
    })
    t.after(() => child.kill())
    const page = (path, cookie = '') =>
      fetch(site + path, { headers: { cookie }, redirect: 'manual' })
    let ready = false
    for (let i = 0; i < 160 && child.exitCode === null; i++) {
      try {
        if ((await page('/login')).ok) {
          ready = true
          break
        }
      } catch {
        /* waiting for listen */
      }
      await pause(200)
    }
    assert.ok(ready, log)
    const mutate = (path, method, body, cookie = '', origin = site) =>
      fetch(`${site}/api/elora/${path}`, {
        method,
        headers: {
          origin,
          cookie,
          ...(typeof body === 'string'
            ? { 'content-type': 'application/json' }
            : {}),
        },
        body,
      })
    const credentials = JSON.stringify({
      phone: api.account.phone,
      password: 'fixture-password',
    })

    await t.test(
      'public rendering, search, pagination and privacy',
      async () => {
        for (const path of ['/', '/ceremonies/7']) {
          const html = await (await page(path)).text()
          assert.ok(html.includes(api.profile.display_name))
          assert.ok(!html.includes(api.account.phone))
        }
        const invalid = await page('/ceremonies/4294967296')
        assert.match(await invalid.text(), /این صفحه پیدا نشد/)
        assert.equal(api.rejectedProfileCalls(), 0)
        const q = 'گل & باغ'
        const results = await page(`/ceremonies?q=${encodeURIComponent(q)}&page=2`)
        assert.equal(results.status, 200)
        await results.text()
        assert.equal(api.query().q, q)
        assert.equal(api.query().page, '2')
        assert.match(
          await (await page('/ceremonies?order=random')).text(),
          /seed=42/,
        )
        assert.ok(
          (await (await page('/services')).text()).includes(
            api.category.name_local,
          ),
        )
      },
    )
    let cookie
    await t.test(
      'private routes, registration, login and HttpOnly session',
      async () => {
        const denied = await page('/dashboard')
        assert.match(
          denied.headers.get('location') || (await denied.text()),
          /login\?reason=session/,
        )
        assert.equal((await mutate('me/profile', 'PATCH', '{}')).status, 401)
        assert.equal(
          (
            await mutate(
              'auth/login',
              'POST',
              credentials,
              '',
              'https://different.example',
            )
          ).status,
          403,
        )
        assert.equal(
          (
            await mutate(
              'auth/login',
              'POST',
              JSON.stringify({ password: 'wrong' }),
            )
          ).status,
          401,
        )
        for (const path of ['auth/register', 'auth/login']) {
          const r = await mutate(path, 'POST', credentials)
          assert.equal(r.status, 204)
          assert.equal(await r.text(), '')
          const header = r.headers.get('set-cookie')
          assert.match(header, /HttpOnly/i)
          assert.match(header, /Secure/i)
          cookie = header.split(';')[0]
        }
        assert.ok(
          (await (await page('/dashboard', cookie)).text()).includes(
            api.account.phone,
          ),
        )
        assert.ok(
          (await (await page('/dashboard/ceremony', cookie)).text()).includes(
            api.category.name_local,
          ),
        )
        assert.ok(
          (await (await page('/dashboard/portfolio', cookie)).text()).includes(
            'افزودن نمونه‌کار',
          ),
        )
      },
    )
    await t.test(
      'profile patch, multipart uploads, brand removal and logout',
      async () => {
        const name = 'نام ویرایش‌شده'
        assert.equal(
          (
            await mutate(
              'me/profile',
              'PATCH',
              JSON.stringify({ display_name: name }),
              cookie,
            )
          ).status,
          200,
        )
        assert.ok((await (await page('/ceremonies/7')).text()).includes(name))
        const form = new FormData()
        form.set(
          'file',
          new Blob(['fixture-content'], { type: 'image/png' }),
          'test.png',
        )
        for (const [path, method] of [
          ['me/brand-image', 'PUT'],
          ['me/portfolio', 'POST'],
        ]) {
          assert.ok((await mutate(path, method, form, cookie)).ok)
          assert.match(api.upload().type, /multipart\/form-data; boundary=/)
          assert.match(api.upload().body, /name="file"/)
          assert.match(api.upload().body, /fixture-content/)
        }
        assert.equal(
          (await mutate('me/brand-image', 'DELETE', undefined, cookie)).status,
          204,
        )
        const gallery = await (await page('/dashboard/portfolio', cookie)).text()
        assert.match(gallery, /نمونه‌کارهای منتشرشده/)
        assert.match(gallery, /انتشار نمونه‌کار/)
        const remove = (path, session = cookie, origin = site) => mutate(`me/portfolio/${path}`, 'DELETE', undefined, session, origin)
        // Row 10 is a real OTHER item. Sending the first asset's ID as the row
        // must never delete that other item, even under the same owner.
        assert.equal((await mutate('me/portfolio', 'POST', form, cookie)).status, 201)
        assert.match(gallery, /حذف نمونه‌کار/)
        assert.match(gallery, /\/files\/portfolio\/00000000-0000-0000-0000-000000000000\.png/)
        assert.doesNotMatch(await (await page('/ceremonies/7')).text(), /حذف نمونه‌کار/)
        assert.equal((await remove('10?asset=10&page=1')).status, 409)
        assert.equal((await remove('9?asset=10&page=2')).status, 409)
        assert.equal((await remove('4294967296?asset=10&page=1')).status, 404)
        assert.equal((await remove('9')).status, 400)
        assert.equal((await remove('9?asset=10&page=1', '')).status, 401)
        assert.equal((await remove('9?asset=10&page=1', cookie, 'https://different.example')).status, 403)
        api.legacy(true)
        const oldGallery = await (await page('/dashboard/portfolio', cookie)).text()
        assert.doesNotMatch(oldGallery, /حذف نمونه‌کار/)
        assert.match(oldGallery, /نسخهٔ فعلی سرور/)
        assert.equal((await remove('9?asset=10&page=1')).status, 409)
        api.legacy(false)
        assert.equal(api.deleteCalls(), 0)
        assert.equal((await remove('9?asset=10&page=1')).status, 204)
        assert.deepEqual(api.assetIDs(), [11])
        assert.equal((await remove('9?asset=10&page=1')).status, 409)
        assert.equal(api.deleteCalls(), 1)
        const logout = await mutate('logout', 'POST', undefined, cookie)
        assert.equal(logout.status, 204)
        assert.match(logout.headers.get('set-cookie'), /elora_session=;/)
      },
    )
    await t.test('media metadata, conditional requests and full-response fallback', async () => {
      const url = `${site}/files/portfolio/00000000-0000-0000-0000-000000000000.webm`
      const head = await fetch(url, { method: 'HEAD' })
      assert.equal(api.mediaMethod(), 'HEAD')
      assert.equal(head.status, 200)
      assert.equal(await head.text(), '')
      const cached = await fetch(url, { headers: { 'if-none-match': '"fixture"' } })
      assert.equal(cached.status, 304)
      assert.equal(cached.headers.get('etag'), '"fixture"')
      const full = await fetch(url, { headers: { range: 'bytes=0-2' } })
      assert.equal(full.status, 200)
      assert.equal(await full.text(), '0123456789')
    })
    await t.test('range responses from the media route', async () => {
      const r = await fetch(
        `${site}/files/portfolio/00000000-0000-0000-0000-000000000000.mp4`,
        { headers: { range: 'bytes=0-2' } },
      )
      assert.equal(r.status, 206)
      assert.equal(r.headers.get('content-range'), 'bytes 0-2/10')
      assert.equal(await r.text(), 'abc')
    })
  },
)
