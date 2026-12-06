import Image from 'next/image'
import Link from 'next/link'
import { Profiles } from '@/components/Directory'
import { get } from '@/lib/server'
import type { Many, Profile } from '@/lib/types'
export default async function Home() {
  const result = await get<Many<Profile>>('profiles/random?limit=4')
  return (
    <div className="stack">
      <section className="hero">
        <div className="intro">
          <span className="eyebrow">راهنمای گل‌آرایی و تشریفات</span>
          <h1>مجموعهٔ مناسب مراسمتان را پیدا کنید</h1>
          <p>
            نمونه‌کارها را ببینید و از طریق شماره‌ای که هر مجموعه منتشر کرده،
            مستقیم با آن تماس بگیرید.
          </p>
          <div className="row">
            <Link className="btn" href="/ceremonies">
              جست‌وجوی مجموعه‌ها
            </Link>
            <Link href="/register">معرفی کسب‌وکار من</Link>
          </div>
        </div>
        <Image
          src="/banner/gol-bale8.jpg"
          alt="گل‌آرایی مراسم"
          width={620}
          height={430}
          priority
        />
      </section>
      <section className="stack">
        <div className="intro">
          <span className="eyebrow">کشف مجموعه‌ها</span>
          <h2>از میان پروفایل‌های عمومی</h2>
        </div>
        <Profiles items={result.data} />
        <Link href="/ceremonies">دیدن همهٔ مجموعه‌ها ←</Link>
      </section>
    </div>
  )
}
