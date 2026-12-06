import Link from 'next/link'
import { get } from '@/lib/server'
import { label, type Category, type One } from '@/lib/types'
export const metadata = { title: 'دسته‌بندی خدمات' }
export default async function Page() {
  const { data } = await get<One<Category[]>>('categories')
  return (
    <div className="stack">
      <header className="intro">
        <span className="eyebrow">خدمات مراسم</span>
        <h1>دسته‌بندی‌ها</h1>
        <p>
          مجموعه‌ها هنگام تکمیل پروفایل، حوزهٔ فعالیت خود را از این فهرست انتخاب
          می‌کنند.
        </p>
      </header>
      {data.length ? (
        <div className="grid">
          {data.map((c) => (
            <article className="tile" key={c.id}>
              <h2>{label(c)}</h2>
              {c.name_local && c.name !== c.name_local && (
                <small dir="auto">{c.name}</small>
              )}
            </article>
          ))}
        </div>
      ) : (
        <p className="empty">هنوز دسته‌بندی‌ای ثبت نشده است.</p>
      )}
      <Link href="/ceremonies">جست‌وجو در مجموعه‌ها ←</Link>
    </div>
  )
}
