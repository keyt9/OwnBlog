import { post } from '@/utils/request'
import type { ListQuery, Paginated, PostListItem } from '@/types/api'

/** 后台文章。路径末段是动作，所有参数在 body。 */
export const adminPostApi = {
  list: (q: ListQuery = {}) => post<Paginated<PostListItem>>('/admin/posts/list', q),

  detail: (id: number) => post<PostForm>('/admin/posts/detail', { id }),

  create: (body: PostPayload) =>
    post<{ id: number; slug: string; status: number }>('/admin/posts/create', body),

  update: (body: PostPayload & { id: number }) =>
    post<{ id: number; slug: string; status: number }>('/admin/posts/update', body),

  publish: (id: number) => post<{ id: number; status: number }>('/admin/posts/publish', { id }),

  unpublish: (id: number) => post<{ id: number; status: number }>('/admin/posts/unpublish', { id }),

  remove: (id: number) => post<void>('/admin/posts/delete', { id }),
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
