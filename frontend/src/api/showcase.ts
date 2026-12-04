import { post } from '@/utils/request'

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
  skills: () => post<{ items: SkillItem[] }>('/skills/list'),

  projects: (featuredOnly = false) =>
    post<{ items: ProjectItem[] }>('/projects/list', { featuredOnly }),

  project: (slug: string) => post<ProjectDetail>('/projects/detail', { slug }),

  interests: (category?: InterestCategory) =>
    post<{ items: InterestItem[] }>('/interests/list', category ? { category } : {}),
}
