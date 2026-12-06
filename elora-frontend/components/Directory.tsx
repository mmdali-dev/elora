import type { ReactNode } from 'react'
import Image from 'next/image'
import Link from 'next/link'
import {
  date,
  label,
  mediaSrc,
  num,
  type Category,
  type Media,
  type Meta,
  type Profile,
} from '@/lib/types'

export function Tags({ categories }: { categories: Category[] }) {
  return (
    <div className="tags">
      {categories.map((c) => (
        <span className="pill" key={c.id}>
          {label(c)}
        </span>
      ))}
    </div>
  )
}
export function Profiles({ items }: { items: Profile[] }) {
  if (!items.length)
    return <p className="empty">مجموعه‌ای برای نمایش در این صفحه نیست.</p>
  return (
    <div className="grid">
      {items.map((p) => (
        <article key={p.id} className="tile">
          {p.brand_image ? (
            <Image
              className="cover"
              src={mediaSrc(p.brand_image)}
              alt=""
              width={400}
              height={200}
              unoptimized
            />
          ) : (
            <div aria-hidden="true" className="placeholder">
              {p.display_name.trim().slice(0, 1)}
            </div>
          )}
          <h2>
            <Link href={`/ceremonies/${p.id}`}>{p.display_name}</Link>
          </h2>
          <Tags categories={p.categories} />
          <small>{num(p.portfolio_count)} نمونه‌کار</small>
        </article>
      ))}
    </div>
  )
}
export function Gallery({ items, action }: { items: Media[]; action?: (item: Media) => ReactNode }) {
  if (!items.length)
    return <p className="empty">در این صفحه نمونه‌کاری برای نمایش نیست.</p>
  return (
    <div className="grid gallery">
      {items.map((m) => (
        <figure className="tile" key={m.id}>
          {m.media_type === 'video' ? (
            <video
              controls
              preload="metadata"
              src={mediaSrc(m)}
              aria-label="ویدیوی نمونه‌کار"
            />
          ) : (
            <a href={mediaSrc(m)}>
              <Image
                src={mediaSrc(m)}
                width={500}
                height={360}
                unoptimized
                alt="مشاهدهٔ تصویر نمونه‌کار"
              />
            </a>
          )}
          <figcaption>
            <small>
              {m.media_type === 'video' ? 'ویدیو' : 'تصویر'} ·{' '}
              {date(m.created_at)}
            </small>
            {action?.(m)}
          </figcaption>
        </figure>
      ))}
    </div>
  )
}
export function Pager({
  meta,
  path,
  query = {},
}: {
  meta: Meta
  path: string
  query?: Record<string, string>
}) {
  const url = (page: number) =>
    `${path}?${new URLSearchParams({ ...query, page: String(page) })}`
  if (meta.page === 1 && !meta.has_next) return null
  return (
    <nav className="pager" aria-label="صفحه‌بندی">
      {meta.page > 1 && (
        <Link
          href={url(
            Math.max(1, Math.min(meta.total_pages || 1, meta.page - 1)),
          )}
        >
          صفحهٔ قبل
        </Link>
      )}
      <span>صفحهٔ {num(meta.page)}</span>
      {meta.has_next && <Link href={url(meta.page + 1)}>صفحهٔ بعد</Link>}
    </nav>
  )
}
