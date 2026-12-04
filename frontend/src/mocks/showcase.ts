/**
 * 占位数据。技术栈 / 作品 / 爱好三块内容还没定，
 * 先用与接口同结构的 fixture，接口就绪后把 VITE_USE_MOCK 关掉即可。
 *
 * 文案写「待补充」而不是 lorem ipsum：既看得出中文排版，也一眼知道没做完。
 */

export interface MockSkill {
  id: number
  category: string
  name: string
  level: number
  note: string
}

export const mockSkills: MockSkill[] = [
  { id: 1, category: '语言', name: 'TypeScript', level: 4, note: '待补充：用它做过什么' },
  { id: 2, category: '语言', name: 'Go', level: 3, note: '待补充：用它做过什么' },
  { id: 3, category: '框架与库', name: 'Vue 3', level: 4, note: '待补充：用它做过什么' },
  { id: 4, category: '框架与库', name: 'Gin', level: 3, note: '待补充：用它做过什么' },
  { id: 5, category: '数据库与存储', name: 'PostgreSQL', level: 3, note: '待补充：用它做过什么' },
  { id: 6, category: '数据库与存储', name: 'Redis', level: 3, note: '待补充：用它做过什么' },
]

export interface MockProject {
  id: number
  name: string
  summary: string
  role: string
  stack: string[]
}

export const mockProjects: MockProject[] = [
  {
    id: 1,
    name: '作品待补充',
    summary: '一句话说清「是什么 + 解决了什么」，细节放详情页。',
    role: '角色待补充',
    stack: ['待补充'],
  },
  {
    id: 2,
    name: '作品待补充',
    summary: '一句话说清「是什么 + 解决了什么」，细节放详情页。',
    role: '角色待补充',
    stack: ['待补充'],
  },
]

export interface MockInterest {
  id: number
  category: 'music' | 'game' | 'reading' | 'life'
  title: string
  subtitle: string
  note: string
}

export const mockInterests: MockInterest[] = [
  { id: 1, category: 'music', title: '曲名待补充', subtitle: '艺人', note: '一句为什么喜欢' },
  { id: 2, category: 'music', title: '曲名待补充', subtitle: '艺人', note: '一句为什么喜欢' },
  { id: 3, category: 'music', title: '曲名待补充', subtitle: '艺人', note: '一句为什么喜欢' },
  { id: 4, category: 'music', title: '曲名待补充', subtitle: '艺人', note: '一句为什么喜欢' },
]
