'use client'
import { useEffect, useRef, useState } from 'react'
import Image from 'next/image'
import { useRouter } from 'next/navigation'
import { mediaSrc, type Media } from '@/lib/types'
import { send, useTask, Notice } from './task'
export function Upload({
  kind,
  current,
}: {
  kind: 'brand' | 'portfolio'
  current?: Media | null
}) {
  const brand = kind === 'brand'
  const path = brand ? 'me/brand-image' : 'me/portfolio'
  const router = useRouter()
  const { run, pending, notice, clearNotice } = useTask()
  const [draft, setDraft] = useState<{ file: File; url: string } | null>(null)
  const input = useRef<HTMLInputElement>(null)
  // Revoke each local preview on replacement, cancellation, publication or unmount.
  useEffect(() => {
    return () => {
      if (draft) URL.revokeObjectURL(draft.url)
    }
  }, [draft])
  return (
    <section className="panel fields">
      <h2>{brand ? 'تصویر برند' : 'افزودن نمونه‌کار'}</h2>
      {brand && current && (
        <Image
          alt="تصویر فعلی برند"
          className="brand"
          width={100}
          height={100}
          unoptimized
          src={mediaSrc(current)}
        />
      )}
      <form
        className="fields"
        method="post"
        onSubmit={(e) => {
          e.preventDefault()
          const form = e.currentTarget
          const f = new FormData(form)
          void run(
            async () => {
              if (!(f.get('file') as File)?.size)
                throw new Error('یک فایل غیرخالی انتخاب کنید.')
              await send(path, brand ? 'PUT' : 'POST', f)
              form.reset()
              setDraft(null)
              router.refresh()
            },
            brand ? 'تصویر برند به‌روز شد.' : 'نمونه‌کار منتشر شد.',
          )
        }}
      >
        <label>
          انتخاب {brand ? 'تصویر' : 'تصویر یا ویدیو'}
          <input
            type="file"
            name="file"
            ref={input}
            disabled={pending}
            onChange={(e) => {
              clearNotice()
              if (brand) return
              const file = e.currentTarget.files?.[0]
              setDraft(file ? { file, url: URL.createObjectURL(file) } : null)
            }}
            accept={
              'image/jpeg,image/png,image/webp' +
              (brand ? '' : ',video/mp4,video/webm')
            }
            required
          />
        </label>
        <small>
          {brand
            ? 'JPEG، PNG یا WebP. بارگذاری جدید، تصویر قبلی را جایگزین می‌کند.'
            : 'JPEG، PNG، WebP، MP4 یا WebM؛ هر بار یک فایل.'}
        </small>
        {!brand && (
          <p id="publish-note">
            فایل تا زمانی که «انتشار نمونه‌کار» را نزنید ارسال نمی‌شود. پس از انتشار در گالری عمومی نمایش داده می‌شود.
          </p>
        )}
        {!brand && draft && (
          <figure className="gallery fields">
            <figcaption>پیش‌نمایش · <bdi>{draft.file.name}</bdi></figcaption>
            {['video/mp4', 'video/webm'].includes(draft.file.type) ? (
              <video
                key={draft.url}
                src={draft.url}
                controls
                preload="metadata"
                aria-label="پیش‌نمایش ویدیو"
              />
            ) : ['image/jpeg', 'image/png', 'image/webp'].includes(draft.file.type) ? (
              <Image
                src={draft.url}
                alt="پیش‌نمایش تصویر انتخاب‌شده"
                width={500}
                height={360}
                unoptimized
              />
            ) : (
              <small>پیش‌نمایش این فایل در دسترس نیست.</small>
            )}
          </figure>
        )}
        <div className="row">
          <button
            type="submit"
            disabled={pending || (!brand && !draft)}
            aria-describedby={brand ? undefined : 'publish-note'}
          >
            {pending ? 'در حال ارسال…' : brand ? 'بارگذاری' : 'انتشار نمونه‌کار'}
          </button>
          {!brand && draft && (
            <button
              type="button"
              className="secondary"
              disabled={pending}
              onClick={() => {
                if (input.current) input.current.value = ''
                setDraft(null)
                clearNotice()
                input.current?.focus()
              }}
            >
              کنار گذاشتن فایل
            </button>
          )}
        </div>
      </form>
      {brand && current && (
        <button
          className="danger"
          disabled={pending}
          onClick={() => {
            if (window.confirm('تصویر برند حذف شود؟'))
              void run(async () => {
                await send(path, 'DELETE')
                router.refresh()
              }, 'تصویر برند حذف شد.')
          }}
        >
          حذف تصویر برند
        </button>
      )}
      <Notice notice={notice} />
    </section>
  )
}
