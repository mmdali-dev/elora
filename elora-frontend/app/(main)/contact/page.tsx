import Link from 'next/link'
export const metadata = { title: 'تماس با مجموعه‌ها' }
export default function Page() {
  return (
    <article className="panel reading stack">
      <h1>تماس با مجموعه‌ها</h1>
      <p>
        نام مجموعه را جست‌وجو کنید و وارد پروفایل آن شوید. اگر مجموعه شمارهٔ
        تماس عمومی ثبت کرده باشد، می‌توانید از همان صفحه تماس بگیرید.
      </p>
      <Link href="/ceremonies">رفتن به فهرست مجموعه‌ها</Link>
    </article>
  )
}
