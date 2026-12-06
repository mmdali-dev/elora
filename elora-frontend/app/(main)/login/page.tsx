import { AuthForm } from '@/components/AuthForm'
import type { Query } from '@/lib/types'
export const metadata = { title: 'ورود' }
export default async function Page({
  searchParams,
}: {
  searchParams: Promise<Query>
}) {
  return <AuthForm expired={(await searchParams).reason === 'session'} />
}
