import Link from 'next/link'
import { me } from '@/lib/server'
import { num, date } from '@/lib/types'
export default async function Page() {
  const account = await me()
  const p = account.profile
  return (
    <div className="stack">
      <header className="intro">
        <span className="eyebrow">داشبورد کسب‌وکار</span>
        <h1>{p.display_name || 'حساب من'}</h1>
        <p>
          شمارهٔ ورود: <bdi>{account.phone}</bdi> · عضویت از{' '}
          {date(account.created_at)}
        </p>
      </header>
      <div className="grid">
        <section className="tile">
          <h2>پروفایل مجموعه</h2>
          <p>
            {p.display_name.trim()
              ? 'پروفایل شما در فهرست عمومی نمایش داده می‌شود.'
              : 'برای نمایش در جست‌وجو، نام مجموعه را ثبت کنید.'}
          </p>
          <Link href="/dashboard/ceremony">ویرایش پروفایل</Link>
          {p.display_name.trim() && (
            <Link href={`/ceremonies/${p.id}`}>مشاهدهٔ صفحهٔ عمومی</Link>
          )}
        </section>
        <section className="tile">
          <h2>گالری نمونه‌کارها</h2>
          <p>{num(p.portfolio_count)} نمونه‌کار ثبت شده است.</p>
          <Link href="/dashboard/portfolio">مشاهده و افزودن نمونه‌کار</Link>
        </section>
      </div>
    </div>
  )
}
