import { useRef, useState } from 'react'

const names: Record<string, string> = {
  phone: 'شمارهٔ ورود',
  password: 'رمز عبور',
  display_name: 'نام مجموعه',
  business_phone: 'شمارهٔ عمومی',
  bio: 'معرفی',
  category_ids: 'دسته‌بندی‌ها',
  file: 'فایل',
}
const errors: Record<number, string> = {
  400: 'اطلاعات واردشده را بررسی کنید.',
  401: 'شماره یا رمز عبور درست نیست.',
  403: 'ارسال درخواست از این نشانی مجاز نیست.',
  404: 'مورد درخواستی دیگر وجود ندارد.',
  409: 'این شماره قبلاً ثبت شده است.',
  413: 'حجم فایل از حد مجاز سرور بیشتر است.',
  415: 'قالب یا محتوای فایل پذیرفته نشد.',
  429: 'تعداد درخواست‌ها زیاد است.',
}
export async function send(
  path: string,
  method: string,
  body?: FormData | Record<string, unknown>,
) {
  const multipart = body instanceof FormData
  const res = await fetch(`/api/elora/${path}`, {
    method,
    headers: body && !multipart ? { 'Content-Type': 'application/json' } : {},
    body: multipart ? body : JSON.stringify(body),
  })
  if (res.ok) return
  if (res.status === 401 && path.startsWith('me/')) {
    window.location.replace('/login?reason=session')
    throw new Error('نشست شما پایان یافته است.')
  }
  const error = (await res.json().catch(() => ({}))).error
  const fields = Object.keys(error?.fields || {})
    .map((k) => names[k] || k)
    .join('، ')
  const retry = res.headers.get('retry-after')
  throw new Error(
    [
      res.status === 409 && path.startsWith('me/portfolio/')
        ? 'فهرست تغییر کرده است. صفحه را تازه کنید و نمونه‌کار را دوباره انتخاب کنید.'
        : errors[res.status] || 'ارتباط با سرور برقرار نشد. دوباره تلاش کنید.',
      fields,
      retry && `پس از ${retry} ثانیه دوباره تلاش کنید.`,
    ]
      .filter(Boolean)
      .join(' '),
  )
}

export function useTask() {
  const lock = useRef(false)
  const [pending, setPending] = useState(false)
  const [notice, setNotice] = useState({ message: '', error: false })
  async function run(action: () => Promise<string | void>, success = '') {
    if (lock.current) return
    lock.current = true
    setPending(true)
    setNotice({ message: '', error: false })
    try {
      const message = await action()
      setNotice({ message: message ?? success, error: false })
    } catch (e) {
      setNotice({
        message:
          e instanceof TypeError
            ? 'اتصال شبکه را بررسی کنید و دوباره تلاش کنید.'
            : e instanceof Error
              ? e.message
              : 'درخواست انجام نشد.',
        error: true,
      })
    } finally {
      lock.current = false
      setPending(false)
    }
  }
  function clearNotice() {
    setNotice({ message: '', error: false })
  }
  return { pending, run, notice, clearNotice }
}
export function Notice({
  notice,
}: {
  notice: { message: string; error: boolean }
}) {
  return (
    <p className={notice.error ? 'error' : 'ok'} role="status">
      {notice.message}
    </p>
  )
}
