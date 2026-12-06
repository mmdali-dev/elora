'use client'
import Link from 'next/link'
export default function ErrorPage({ reset }: { reset: () => void }) {
  return (
    <section className="panel stack" role="alert">
      <h1>دریافت اطلاعات ممکن نشد</h1>
      <p>اتصال به سرویس را بررسی کنید و دوباره تلاش کنید.</p>
      <div className="row">
        <button onClick={reset}>تلاش دوباره</button>
        <Link href="/">صفحهٔ اصلی</Link>
      </div>
    </section>
  )
}
