import { request } from '@/utils/request'

export interface SkillItem {
  id: number
  name: string
  icon: string
  level: number
  years: number
  description: string
  evidenceUrl: string
  category: string
  sort: number
}

export interface ProjectItem {
  id: number
  slug: string
  name: string
  summary: string
  coverUrl: string
  role: string
  techStack: string
  repoUrl: string
  demoUrl: string
  isFeatured: boolean
  startedAt: string | null
  endedAt: string | null
}

export interface ProjectDetail extends ProjectItem {
  contentHtml: string
}

export type InterestCategory = 'music' | 'game' | 'reading' | 'life'

export interface InterestItem {
  id: number
  category: InterestCategory
  title: string
  subtitle: string
  coverUrl: string
  note: string
  linkUrl: string
}

export const showcaseApi = {
  skills: () => request<{ items: SkillItem[] }>({ method: 'POST', url: '/skills/list' }),

  projects: (featuredOnly = false) =>
    request<{ items: ProjectItem[] }>({ method: 'POST', url: '/projects/list', data: { featuredOnly } }),

  project: (slug: string) =>
    request<ProjectDetail>({ method: 'POST', url: '/projects/detail', data: { slug } }),

  interests: (category?: InterestCategory) =>
    request<{ items: InterestItem[] }>({
      method: 'POST',
      url: '/interests/list',
      data: category ? { category } : {},
    }),
}
