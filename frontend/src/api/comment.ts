import { request } from '@/utils/request'

export interface CommentAuthor {
  id: number
  nickname: string
  avatarUrl: string
}

export interface CommentItem {
  id: number
  content: string
  status: 0 | 1 | 2 | 3
  likeCount: number
  createdAt: string
  author: CommentAuthor
  replyToName?: string
  replies?: CommentItem[]
}

export const commentApi = {
  list: (postId: number) =>
    request<{ items: CommentItem[] }>({ method: 'POST', url: '/comments/list', data: { postId } }),

  create: (body: { postId: number; content: string; parentId?: number; replyTo?: number }) =>
    request<{ id: number; status: number }>({ method: 'POST', url: '/comments/create', data: body }),
}

export const adminCommentApi = {
  list: (body: { status?: number; page?: number; perPage?: number } = {}) =>
    request<{
      items: (CommentItem & { postTitle?: string; postSlug?: string })[]
      pagination: { page: number; perPage: number; total: number; totalPages: number; hasNext: boolean }
    }>({ method: 'POST', url: '/admin/comments/list', data: body }),

  approve: (id: number) =>
    request<unknown>({ method: 'POST', url: '/admin/comments/approve', data: { id } }),
  hide: (id: number) =>
    request<unknown>({ method: 'POST', url: '/admin/comments/hide', data: { id } }),
  remove: (id: number) =>
    request<void>({ method: 'POST', url: '/admin/comments/delete', data: { id } }),
}
