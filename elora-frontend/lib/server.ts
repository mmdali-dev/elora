import 'server-only'
import { cookies } from 'next/headers'
import { notFound, redirect } from 'next/navigation'
import { cache } from 'react'
import type { Account, One } from './types'

export const backend = new URL(
  process.env.ELORA_API_ORIGIN || 'http://127.0.0.1:8080',
).origin
export const sessionCookie = 'elora_session'
export const token = async () => (await cookies()).get(sessionCookie)?.value

export async function get<T>(path: string, privateRoute = false): Promise<T> {
  const jwt = privateRoute ? await token() : undefined
  if (privateRoute && !jwt) redirect('/login?reason=session')
  const res = await fetch(`${backend}/api/v1/${path}`, {
    cache: 'no-store',
    redirect: 'error',
    signal: AbortSignal.timeout(15000),
    headers: jwt ? { Authorization: `Bearer ${jwt}` } : {},
  })
  if (res.status === 401 && privateRoute) redirect('/login?reason=session')
  if (res.status === 404) notFound()
  if (!res.ok) throw new Error(`Elora API: HTTP ${res.status}`)
  return res.json()
}
export const me = cache(async () => (await get<One<Account>>('me', true)).data)
