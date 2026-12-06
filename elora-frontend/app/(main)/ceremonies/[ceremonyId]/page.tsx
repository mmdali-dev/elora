import Image from 'next/image'
import Link from 'next/link'
import { notFound } from 'next/navigation'
import { Gallery, Pager, Tags } from '@/components/Directory'
import { get } from '@/lib/server'
import {
  mediaSrc,
  num,
  pageNumber,
  validID,
  type One,
  type Profile,
  type Many,
  type Media,
  type Query,
} from '@/lib/types'
export default async function Page({
  params,
  searchParams,
}: {
  params: Promise<{ ceremonyId: string }>
  searchParams: Promise<Query>
}) {
  const { ceremonyId: id } = await params
  // The Go API accepts positive 32-bit IDs; larger values receive a 400.
  if (!validID(id)) notFound()
  const base = `profiles/${id}`
  const [{ data: p }, portfolio] = await Promise.all([
    get<One<Profile>>(base),
    get<Many<Media>>(
      `${base}/portfolio?page=${pageNumber((await searchParams).page)}&limit=12`,
    ),
  ])
  return (
    <div className="stack">
      <Link href="/ceremonies">بازگشت به مجموعه‌ها</Link>
      <header className="panel stack">
        <div className="row">
          {p.brand_image && (
            <Image
              className="brand"
              alt="تصویر برند"
              width={100}
              height={100}
              unoptimized
              src={mediaSrc(p.brand_image)}
            />
          )}
          <div className="intro">
            <span className="eyebrow">پروفایل مجموعه</span>
            <h1>{p.display_name}</h1>
          </div>
        </div>
        <Tags categories={p.categories} />
        {p.bio && <p className="bio">{p.bio}</p>}
        {p.business_phone ? (
          <p>
            تماس با مجموعه:{' '}
            <a dir="ltr" href={`tel:${p.business_phone}`}>
              {p.business_phone}
            </a>
          </p>
        ) : (
          <p className="muted">شمارهٔ تماس عمومی ثبت نشده است.</p>
        )}
      </header>
      <h2>نمونه‌کارها ({num(portfolio.meta.total)})</h2>
      <Gallery items={portfolio.data} />
      <Pager path={`/ceremonies/${id}`} meta={portfolio.meta} />
    </div>
  )
}
