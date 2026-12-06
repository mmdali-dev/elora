import Link from 'next/link'
export const metadata = { title: 'دربارهٔ الورا' }
export default function Page() {
  return (
    <article className="panel reading stack">
      <span className="eyebrow">دربارهٔ الورا</span>
      <h1>آشنایی با مجموعه‌های مراسم</h1>
      <p>
        الورا جایی برای دیدن نمونه‌کارها و پیدا کردن راه تماس با مجموعه‌هاست. هر
        کسب‌وکار معرفی، حوزهٔ فعالیت، شمارهٔ تماس عمومی و گالری خود را مدیریت
        می‌کند.
      </p>
      <div className="row">
        <Link className="btn" href="/ceremonies">
          مشاهدهٔ مجموعه‌ها
        </Link>
        <Link href="/register">ساخت حساب کسب‌وکار</Link>
      </div>
    </article>
  )
}
