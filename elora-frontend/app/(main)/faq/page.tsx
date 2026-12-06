import Link from 'next/link'
export const metadata = { title: 'پرسش‌های متداول' }
export default function Page() {
  return (
    <article className="panel reading stack">
      <h1>پرسش‌های متداول</h1>
      <details>
        <summary>چطور مجموعه‌ام در جست‌وجو دیده می‌شود؟</summary>
        <p>
          پس از ثبت‌نام، در داشبورد به «ویرایش مجموعه» بروید. نام مجموعه را وارد
          و ذخیره کنید؛ مجموعه‌های بدون نام در فهرست عمومی نیستند.
        </p>
      </details>
      <details>
        <summary>آیا شمارهٔ ورودم نمایش داده می‌شود؟</summary>
        <p>
          خیر. فقط مقداری که در «شمارهٔ تماس عمومی» می‌نویسید در پروفایل مجموعه
          نمایش داده می‌شود.
        </p>
      </details>
      <details>
        <summary>چه فایلی می‌توانم منتشر کنم؟</summary>
        <p>
          برای تصویر برند و گالری از JPEG، PNG یا WebP استفاده کنید. برای گالری
          ویدیوی MP4 یا WebM هم پذیرفته می‌شود. پیش از انتشار نمونه‌کار، فایل را
          بررسی کنید؛ حذف نمونه‌کار از پنل در دسترس نیست.
        </p>
      </details>
      <Link href="/contact">راهنمای تماس با مجموعه‌ها</Link>
    </article>
  )
}
