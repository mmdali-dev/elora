import { get } from '@/lib/server'
import { redirect } from 'next/navigation'
import { DeletePortfolioItem } from '@/components/DeletePortfolioItem'
import { pageNumber, portfolioPageSize, validID, type Media, type Many, type Query } from '@/lib/types'
import { Upload } from '@/components/Upload'
import { Gallery, Pager } from '@/components/Directory'
export default async function Page({
  searchParams,
}: {
  searchParams: Promise<Query>
}) {
  const { data, meta } = await get<Many<Media>>(
    `me/portfolio?page=${pageNumber((await searchParams).page)}&limit=${portfolioPageSize}`,
    true,
  )
  // Deleting the last item on a later page should not strand the owner there.
  if (meta.page > Math.max(1, meta.total_pages)) {
    redirect(`/dashboard/portfolio?page=${Math.max(1, meta.total_pages)}`)
  }
  return (
    <div className="stack">
      <header className="intro">
        <h1>نمونه‌کارهای مجموعه</h1>
        <p>برای افزودن عکس یا ویدیو به گالری، ابتدا فایل را انتخاب و بررسی کنید.</p>
      </header>
      <Upload kind="portfolio" />
      <section className="stack" aria-labelledby="published-portfolio">
        <h2 id="published-portfolio">نمونه‌کارهای منتشرشده</h2>
        <Gallery items={data} action={(m) => (
          typeof m.portfolio_media_id === 'number' && validID(String(m.portfolio_media_id))
            ? <DeletePortfolioItem row={m.portfolio_media_id} asset={m.id} page={meta.page} />
            : <p className="muted">حذف این نمونه‌کار با نسخهٔ فعلی سرور در دسترس نیست.</p>
        )} />
        <Pager path="/dashboard/portfolio" meta={meta} />
      </section>
    </div>
  )
}
