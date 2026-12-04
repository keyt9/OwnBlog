import { post } from '@/utils/request'
import type { ListQuery, Paginated, PostDetail, PostListItem } from '@/types/api'

/**
 * 文章接口。路径末段是动作，参数全在 body —— 与后端第 11 章一致。
 */
export const postApi = {
  list: (q: ListQuery = {}) => post<Paginated<PostListItem>>('/posts/list', q),

  detail: (idOrSlug: string) => post<PostDetail>('/posts/detail', { idOrSlug }),

  categories: () => post<{ items: { id: number; name: string; slug: string }[] }>('/categories/list'),

  tags: () => post<{ items: { id: number; name: string; slug: string }[] }>('/tags/list'),
}
