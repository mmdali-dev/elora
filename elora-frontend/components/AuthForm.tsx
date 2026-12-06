'use client'
import Link from 'next/link'
import { digits } from '@/lib/types'
import { send, useTask, Notice } from './task'
export function AuthForm({
  register = false,
  expired = false,
}: {
  register?: boolean
  expired?: boolean
}) {
  const { pending, run, notice } = useTask()
  return (
    <section className="narrow panel stack">
      <header className="intro">
        <span className="eyebrow">حساب کسب‌وکار</span>
        <h1>{register ? 'ساخت حساب' : 'ورود به الورا'}</h1>
        <p>
          {expired
            ? 'برای دسترسی به داشبورد دوباره وارد شوید.'
            : 'از شمارهٔ تلفن و رمز عبور خود استفاده کنید.'}
        </p>
      </header>
      <form
        method="post"
        className="fields"
        aria-busy={pending}
        onSubmit={(e) => {
          e.preventDefault()
          const f = new FormData(e.currentTarget)
          void run(async () => {
            const password = String(f.get('password'))
            if (
              register &&
              (Array.from(password).length < 10 ||
                new TextEncoder().encode(password).length > 72)
            )
              throw new Error('رمز باید دست‌کم ۱۰ نویسه و حداکثر ۷۲ بایت باشد.')
            if (register && password !== f.get('confirm'))
              throw new Error('تکرار رمز با رمز عبور یکسان نیست.')
            await send(register ? 'auth/register' : 'auth/login', 'POST', {
              phone: digits(String(f.get('phone'))),
              password,
            })
            window.location.replace(
              register ? '/dashboard/ceremony' : '/dashboard',
            )
          })
        }}
      >
        <label>
          شمارهٔ تلفن
          <input
            name="phone"
            dir="ltr"
            type="tel"
            autoComplete="username"
            maxLength={64}
            required
          />
        </label>
        <label>
          رمز عبور
          <input
            dir="auto"
            name="password"
            type="password"
            autoComplete={register ? 'new-password' : 'current-password'}
            required
          />
        </label>
        {register && (
          <>
            <small>
              حداقل ۱۰ نویسه و حداکثر ۷۲ بایت؛ فاصله‌های رمز هم حساب می‌شوند.
            </small>
            <label>
              تکرار رمز عبور
              <input
                name="confirm"
                type="password"
                autoComplete="new-password"
                required
              />
            </label>
          </>
        )}
        <button disabled={pending}>
          {pending ? 'در حال ارسال…' : register ? 'ثبت‌نام' : 'ورود'}
        </button>
        <Notice notice={notice} />
      </form>
      <Link href={register ? '/login' : '/register'}>
        {register ? 'حساب دارم؛ ورود' : 'حساب ندارم؛ ثبت‌نام'}
      </Link>
    </section>
  )
}
export function Logout() {
  const { pending, run, notice } = useTask()
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        void run(async () => {
          await send('logout', 'POST')
          window.location.replace('/login')
        })
      }}
    >
      <button className="secondary" disabled={pending}>
        خروج
      </button>
      <Notice notice={notice} />
    </form>
  )
}
