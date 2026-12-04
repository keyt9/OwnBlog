/** RFC 9457 错误体，与后端 5.6 完全一致。 */
export interface Problem {
  type: string
  title: string
  status: number
  detail?: string
  instance?: string
  traceId?: string
}

/** 列表接口统一出参。 */
export interface Paginated<T> {
  items: T[]
  pagination: {
    page: number
    perPage: number
    total?: number
    totalPages?: number
    hasNext: boolean
  }
}

export type PostStatus = 0 | 1 | 2

export interface PostListItem {
  id: number
  slug: string
  title: string
  summary: string
  coverUrl: string
  categoryId: number | null
  category?: string
  tags: string[]
  viewCount: number
  likeCount: number
  commentCount: number
  readingTime: number
  isPinned: boolean
  status: PostStatus
  publishedAt: string | null
  updatedAt?: string | null
}

export interface Author {
  id: number
  username: string
  nickname: string
  avatarUrl: string
  bio: string
  github: string
  website: string
}

export interface PostDetail extends Omit<PostListItem, 'tags'> {
  contentMd: string
  contentHtml: string
  author: Author
  tags: string[]
  liked: boolean
  prevSlug?: string
  nextSlug?: string
}

export interface ListQuery {
  page?: number
  perPage?: number
  sort?: { field: string; order: 'asc' | 'desc' }[]
  categoryId?: number
  tag?: string
  q?: string
  status?: PostStatus
  withTotal?: boolean
}

export interface SiteInfo {
  title: string
  subtitle: string
  author: string
  description: string
  keywords: string[]
  icp: string
  social: { github: string; email: string; juejin: string }
}

export interface FeatureFlags {
  allowRegister: boolean
  requireEmailVerify: boolean
  commentNeedAudit: boolean
  showMap: boolean
  showStats: boolean
}

export interface LoginResult {
  accessToken: string
  refreshToken: string
  expiresIn: number
  user: Author
  permissions: string[]
}
