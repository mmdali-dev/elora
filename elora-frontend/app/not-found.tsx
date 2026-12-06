import Link from 'next/link'
export default function Page() {
  return (
    <section className="panel stack">
      <h1>این صفحه پیدا نشد</h1>
      <p>ممکن است مجموعه هنوز عمومی نشده باشد یا نشانی صفحه درست نباشد.</p>
      <Link href="/ceremonies">بازگشت به فهرست مجموعه‌ها</Link>
    </section>
  )
}
