import Link from 'next/link'
import { me } from '@/lib/server'
import { Logout } from '@/components/AuthForm'
export const metadata = {
  title: 'داشبورد کسب‌وکار',
  robots: { index: false, follow: false },
}
export default async function Layout({
  children,
}: {
  children: React.ReactNode
}) {
  await me()
  return (
    <div className="stack">
      <nav className="dashnav" aria-label="داشبورد کسب‌وکار">
        <Link href="/dashboard">حساب من</Link>
        <Link href="/dashboard/ceremony">ویرایش مجموعه</Link>
        <Link href="/dashboard/portfolio">نمونه‌کارها</Link>
        <Logout />
      </nav>
      {children}
    </div>
  )
}
