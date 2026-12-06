import Link from 'next/link'
import { get } from '@/lib/server'
import {
  num,
  pageNumber,
  type Many,
  type Profile,
  type Query,
} from '@/lib/types'
import { Pager, Profiles } from '@/components/Directory'
export const metadata = { title: 'مجموعه‌ها' }
export default async function Page({
  searchParams,
}: {
  searchParams: Promise<Query>
}) {
  const s = await searchParams
  const q =
    typeof s.q === 'string' ? Array.from(s.q.trim()).slice(0, 200).join('') : ''
  const random = !q && s.order === 'random'
  const params = new URLSearchParams({
    page: String(pageNumber(s.page)),
    limit: '12',
  })
  if (q) params.set('q', q)
  if (
    random &&
    typeof s.seed === 'string' &&
    /^[1-9]\d{0,18}$/.test(s.seed) &&
    BigInt(s.seed) <= BigInt('9223372036854775807')
  )
    params.set('seed', s.seed)
  const { data, meta } = await get<Many<Profile>>(
    `profiles${random ? '/random' : ''}?${params}`,
  )
  const query: Record<string, string> = {}
  if (random && meta.seed) {
    query.order = 'random'
    query.seed = meta.seed
  }
  if (q) query.q = q
  return (
    <div className="stack">
      <header className="intro">
        <span className="eyebrow">راهنمای الورا</span>
        <h1>مجموعه‌های مراسم</h1>
        <p>با نام مجموعه جست‌وجو کنید یا از میان مجموعه‌های ثبت‌شده بگردید.</p>
      </header>
      <section className="panel fields">
        <form action="/ceremonies" className="search">
          <input
            type="search"
            name="q"
            key={q}
            defaultValue={q}
            maxLength={200}
            placeholder="نام مجموعه"
            aria-label="جست‌وجو با نام مجموعه"
          />
          <button>جست‌وجو</button>
        </form>
        <nav>
          <Link href="/ceremonies">همه به ترتیب نام</Link>
          <Link href="/ceremonies?order=random" prefetch={false}>
            نمایش تصادفی
          </Link>
        </nav>
      </section>
      <p>
        {num(meta.total)} مجموعه{q && ` برای «${q}»`}
      </p>
      <Profiles items={data} />
      <Pager meta={meta} path="/ceremonies" query={query} />
    </div>
  )
}
