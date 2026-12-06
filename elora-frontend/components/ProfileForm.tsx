'use client'
import { useRouter } from 'next/navigation'
import { digits, label, type Category, type Profile } from '@/lib/types'
import { send, useTask, Notice } from './task'
export function ProfileForm({
  profile: p,
  categories,
}: {
  profile: Profile
  categories: Category[]
}) {
  const { pending, run, notice } = useTask()
  const router = useRouter()
  return (
    <form
      className="panel fields"
      onSubmit={(e) => {
        e.preventDefault()
        const f = new FormData(e.currentTarget)
        void run(async () => {
          const patch: Record<string, unknown> = {}
          const next = {
            display_name: String(f.get('display_name')).trim(),
            business_phone: digits(String(f.get('business_phone'))),
            bio: String(f.get('bio')).trim(),
          }
          for (const key of ['display_name', 'business_phone', 'bio'] as const)
            if (p[key] !== next[key]) patch[key] = next[key]
          const ids = f.getAll('category_ids').map(Number)
          if (
            ids.length !== p.categories.length ||
            ids.some((id) => !p.categories.some((c) => c.id === id))
          )
            patch.category_ids = ids
          if (!Object.keys(patch).length) return 'تغییری برای ذخیره نیست.'
          if (
            p.display_name &&
            next.display_name === '' &&
            !window.confirm(
              'با پاک کردن نام، مجموعه از فهرست عمومی پنهان می‌شود. ادامه می‌دهید؟',
            )
          )
            return 'تغییرات ذخیره نشد.'
          await send('me/profile', 'PATCH', patch)
          router.refresh()
        }, 'تغییرات ذخیره شد.')
      }}
    >
      <h2>اطلاعات عمومی</h2>
      <label>
        نام مجموعه
        <input
          name="display_name"
          maxLength={100}
          defaultValue={p.display_name}
        />
      </label>
      <small>نام خالی یعنی مجموعه در فهرست عمومی نمایش داده نشود.</small>
      <label>
        شمارهٔ تماس عمومی
        <input
          name="business_phone"
          type="tel"
          dir="ltr"
          maxLength={64}
          defaultValue={p.business_phone}
        />
      </label>
      <label>
        معرفی مجموعه
        <textarea name="bio" maxLength={2000} defaultValue={p.bio} />
      </label>
      <fieldset>
        <legend>حوزهٔ فعالیت</legend>
        {categories.length ? (
          categories.map((c) => (
            <label className="check" key={c.id}>
              <input
                type="checkbox"
                name="category_ids"
                value={c.id}
                defaultChecked={p.categories.some((x) => x.id === c.id)}
              />
              {label(c)}
            </label>
          ))
        ) : (
          <small>دسته‌بندی‌ای ثبت نشده است.</small>
        )}
      </fieldset>
      <button disabled={pending}>
        {pending ? 'در حال ذخیره…' : 'ذخیرهٔ تغییرات'}
      </button>
      <Notice notice={notice} />
    </form>
  )
}
