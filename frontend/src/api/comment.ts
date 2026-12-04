import { post } from '@/utils/request'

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
  list: (postId: number) => post<{ items: CommentItem[] }>('/comments/list', { postId }),

  create: (body: { postId: number; content: string; parentId?: number; replyTo?: number }) =>
    post<{ id: number; status: number }>('/comments/create', body),
}

export const adminCommentApi = {
  list: (body: { status?: number; page?: number; perPage?: number } = {}) =>
    post<{
      items: (CommentItem & { postTitle?: string; postSlug?: string })[]
      pagination: { page: number; perPage: number; total: number; totalPages: number; hasNext: boolean }
    }>('/admin/comments/list', body),

  approve: (id: number) => post<unknown>('/admin/comments/approve', { id }),
  hide: (id: number) => post<unknown>('/admin/comments/hide', { id }),
  remove: (id: number) => post<void>('/admin/comments/delete', { id }),
}
