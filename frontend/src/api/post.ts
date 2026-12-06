import { request } from '@/utils/request'
import type { ListQuery, Paginated, PostDetail, PostListItem } from '@/types/api'

/**
 * 文章接口。每个方法显式声明 method（当前全站语义为 POST + body）。
 */
export const postApi = {
  list: (q: ListQuery = {}) =>
    request<Paginated<PostListItem>>({ method: 'POST', url: '/posts/list', data: q }),

  detail: (idOrSlug: string) =>
    request<PostDetail>({ method: 'POST', url: '/posts/detail', data: { idOrSlug } }),

  categories: () =>
    request<{ items: { id: number; name: string; slug: string }[] }>({
      method: 'POST',
      url: '/categories/list',
    }),

  tags: () =>
    request<{ items: { id: number; name: string; slug: string }[] }>({
      method: 'POST',
      url: '/tags/list',
    }),
}
