import Image from 'next/image'
import Link from 'next/link'
import type { ReactNode } from 'react'
import { token } from '@/lib/server'

export default async function MainLayout({
  children,
}: {
  children: ReactNode
}) {
  const signed = Boolean(await token())
  return (
    <>
      <a href="#content" className="skip">
        رفتن به محتوا
      </a>
      <header className="site-head">
        <div className="bar">
          <Link href="/" aria-label="الورا، صفحهٔ اصلی">
            <Image
              src="/elora.webp"
              alt="الورا"
              width={148}
              height={41}
              priority
            />
          </Link>
          <nav aria-label="منوی اصلی">
            <Link href="/ceremonies">مجموعه‌ها</Link>
            <Link href="/services">دسته‌بندی‌ها</Link>
            <Link href="/about">دربارهٔ الورا</Link>
          </nav>
          <Link className="btn" href={signed ? '/dashboard' : '/login'}>
            {signed ? 'داشبورد من' : 'ورود / ثبت‌نام'}
          </Link>
        </div>
      </header>
      <main id="content" className="wrap">
        {children}
      </main>
      <footer className="bar foot">
        <span>الورا | راهنمای مجموعه‌های مراسم</span>
        <nav aria-label="پیوندهای راهنما">
          <Link href="/faq">راهنما</Link>
          <Link href="/privacy">حریم خصوصی</Link>
          <Link href="/terms">شرایط استفاده</Link>
        </nav>
      </footer>
    </>
  )
}
