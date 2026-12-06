import { request } from '@/utils/request'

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
    request<CategoryRow>({ method: 'POST', url: '/admin/categories/create', data: body }),

  updateCategory: (body: {
    id: number
    name: string
    slug?: string
    description?: string
    sort?: number
  }) => request<unknown>({ method: 'POST', url: '/admin/categories/update', data: body }),

  removeCategory: (id: number) =>
    request<void>({ method: 'POST', url: '/admin/categories/delete', data: { id } }),

  createTag: (body: { name: string; slug?: string }) =>
    request<TagRow>({ method: 'POST', url: '/admin/tags/create', data: body }),

  updateTag: (body: { id: number; name: string; slug?: string }) =>
    request<unknown>({ method: 'POST', url: '/admin/tags/update', data: body }),

  removeTag: (id: number) =>
    request<void>({ method: 'POST', url: '/admin/tags/delete', data: { id } }),
}
