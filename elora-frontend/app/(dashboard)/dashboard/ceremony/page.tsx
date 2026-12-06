import { get, me } from '@/lib/server'
import type { Category, One } from '@/lib/types'
import { ProfileForm } from '@/components/ProfileForm'
import { Upload } from '@/components/Upload'
export default async function Page() {
  const [{ profile }, cats] = await Promise.all([
    me(),
    get<One<Category[]>>('categories'),
  ])
  return (
    <div className="stack">
      <h1>ویرایش مجموعه</h1>
      <div className="split">
        <ProfileForm profile={profile} categories={cats.data} />
        <Upload kind="brand" current={profile.brand_image} />
      </div>
    </div>
  )
}
