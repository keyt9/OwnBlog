import { request } from '@/utils/request'
import type { ListQuery, Paginated, PostListItem } from '@/types/api'

/** 后台文章。每个方法显式声明 method，参数全在 body。 */
export const adminPostApi = {
  list: (q: ListQuery = {}) =>
    request<Paginated<PostListItem>>({ method: 'POST', url: '/admin/posts/list', data: q }),

  detail: (id: number) =>
    request<PostForm>({ method: 'POST', url: '/admin/posts/detail', data: { id } }),

  create: (body: PostPayload) =>
    request<{ id: number; slug: string; status: number }>({
      method: 'POST',
      url: '/admin/posts/create',
      data: body,
    }),

  update: (body: PostPayload & { id: number }) =>
    request<{ id: number; slug: string; status: number }>({
      method: 'POST',
      url: '/admin/posts/update',
      data: body,
    }),

  publish: (id: number) =>
    request<{ id: number; status: number }>({ method: 'POST', url: '/admin/posts/publish', data: { id } }),

  unpublish: (id: number) =>
    request<{ id: number; status: number }>({ method: 'POST', url: '/admin/posts/unpublish', data: { id } }),

  remove: (id: number) =>
    request<void>({ method: 'POST', url: '/admin/posts/delete', data: { id } }),
}

export interface PostPayload {
  title: string
  slug: string
  summary: string
  coverUrl: string
  contentMd: string
  categoryId: number | null
  tagIds: number[]
  status: 0 | 1 | 2
  visibility: 0 | 1 | 2
  allowComment: boolean
}

/** 编辑页回填用的形状（后端返回的是打平对象）。 */
export interface PostForm {
  id: number
  slug: string
  title: string
  summary: string
  coverUrl: string
  contentMd: string
  categoryId: number | null
  tagIds: number[]
  status: 0 | 1 | 2
  visibility: 0 | 1 | 2
  allowComment: boolean
  publishedAt: string | null
  updatedAt: string
  wordCount: number
  readingTime: number
}
