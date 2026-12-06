import type { Metadata } from 'next'
import { MainLayout } from '@/layouts'
import './globals.css'
export const metadata: Metadata = {
  title: { default: 'الورا | مجموعه‌های مراسم', template: '%s | الورا' },
  description: 'معرفی کسب‌وکارهای مراسم، دسته‌بندی خدمات و نمونه‌کارهای آن‌ها.',
}
export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="fa" dir="rtl">
      <head>
        <meta name="enamad" content="36199504" />
      </head>
      <body>
        <MainLayout>{children}</MainLayout>
      </body>
    </html>
  )
}
