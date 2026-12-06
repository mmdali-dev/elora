'use client'

import { useRouter } from 'next/navigation'
import { useTransition } from 'react'
import { Notice, send, useTask } from './task'

export function DeletePortfolioItem({ row, asset, page }: { row: number; asset: number; page: number }) {
  const router = useRouter()
  const { run, pending, notice } = useTask()
  const [refreshing, startTransition] = useTransition()
  return (
    <div>
      <button
        type="button" className="danger" disabled={pending || refreshing}
        onClick={() => {
          if (!window.confirm('این نمونه‌کار از گالری عمومی حذف شود؟ این کار قابل بازگشت نیست.')) return
          void run(async () => {
            await send(`me/portfolio/${row}?asset=${asset}&page=${page}`, 'DELETE')
            startTransition(() => router.refresh())
          }, 'نمونه‌کار حذف شد.')
        }}
      >
        {pending || refreshing ? 'در حال حذف…' : 'حذف نمونه‌کار'}
      </button>
      <Notice notice={notice} />
    </div>
  )
}
