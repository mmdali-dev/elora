export interface Category {
  id: number
  slug: string
  name: string
  name_local: string
}
export interface Media {
  id: number
  portfolio_media_id?: number // Only the authenticated owner's portfolio supplies the delete key.
  media_type: 'image' | 'video'
  mime_type: string
  url: string
  size: number
  created_at: string
}
export interface Profile {
  id: number
  display_name: string
  business_phone: string
  bio: string
  categories: Category[]
  brand_image: Media | null
  portfolio_count: number
  created_at: string
  updated_at: string
}
export interface Account {
  id: number
  phone: string
  profile: Profile
  created_at: string
}
export interface Meta {
  page: number
  limit: number
  total: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
  seed?: string
}
export interface One<T> {
  data: T
}
export interface Many<T> {
  data: T[]
  meta: Meta
}
export type Query = Record<string, string | string[] | undefined>
export const label = (c: Category) => c.name_local || c.name
export const num = (n: number) => n.toLocaleString('fa-IR')
export const date = (s: string) =>
  new Date(s).toLocaleDateString('fa-IR', { timeZone: 'Asia/Tehran' })
export const portfolioPageSize = 12
export const validID = (raw: string) => /^[1-9]\d{0,9}$/.test(raw) && Number(raw) <= 0xffffffff
export function pageNumber(raw: Query[string]) {
  return typeof raw === 'string' &&
    /^[1-9]\d{0,6}$/.test(raw) &&
    Number(raw) <= 1000000
    ? Number(raw)
    : 1
}
export const digits = (s: string) =>
  s.trim().replace(/[۰-۹٠-٩]/g, (c) => String(c.charCodeAt(0) & 15))
// The Go storage service emits a configured prefix followed by kind/generated filename.
export const mediaSrc = (m: Media) =>
  '/files/' + m.url.split('/').slice(-2).map(encodeURIComponent).join('/')
