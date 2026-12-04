import { post } from '@/utils/request'

export interface CategoryRow {
  id: number
  name: string
  slug: string
  description: string
  sort: number
}

export interface TagRow {
  id: number
  name: string
  slug: string
}

export const adminTaxonomyApi = {
  createCategory: (body: { name: string; slug?: string; description?: string; sort?: number }) =>
    post<CategoryRow>('/admin/categories/create', body),

  updateCategory: (body: { id: number; name: string; slug?: string; description?: string; sort?: number }) =>
    post<unknown>('/admin/categories/update', body),

  removeCategory: (id: number) => post<void>('/admin/categories/delete', { id }),

  createTag: (body: { name: string; slug?: string }) => post<TagRow>('/admin/tags/create', body),

  updateTag: (body: { id: number; name: string; slug?: string }) =>
    post<unknown>('/admin/tags/update', body),

  removeTag: (id: number) => post<void>('/admin/tags/delete', { id }),
}
