<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { postApi } from '@/api/post'
import { showcaseApi, type InterestItem, type ProjectItem, type SkillItem } from '@/api/showcase'
import type { PostListItem } from '@/types/api'
import { toProblem } from '@/utils/request'
import PostCard from '@/views/post/components/postCard/index.vue'
import CardRail from '@/components/base/cardRail.vue'
import SkeletonBlock from '@/components/base/skeletonBlock.vue'
import { mockInterests, mockProjects, mockSkills } from '@/mocks/showcase'

type LoadState = 'loading' | 'ready' | 'error'

const router = useRouter()

// 跳转统一走方法内的 router.push，模板不出现 RouterLink
const goProject = (project: ProjectItem) => {
  router.push(project.slug ? `/projects/${project.slug}` : '/projects')
}

const posts = ref<PostListItem[]>([])
const state = ref<LoadState>('loading')
const problemTitle = ref('')

const skills = ref<SkillItem[]>([])
const projects = ref<ProjectItem[]>([])
const interests = ref<InterestItem[]>([])
const interestTab = ref<'music' | 'game' | 'reading' | 'life'>('music')

const levelText = ['', '了解', '用过', '熟练', '主力', '精通']

async function loadPosts() {
  state.value = 'loading'
  try {
    const res = await postApi.list({ page: 1, perPage: 8 })
    posts.value = res.items ?? []
    state.value = 'ready'
  } catch (e) {
    problemTitle.value = toProblem(e).title
    state.value = 'error'
  }
}

async function loadShowcase() {
  try {
    const [s, p, i] = await Promise.all([
      showcaseApi.skills(),
      showcaseApi.projects(true),
      showcaseApi.interests(),
    ])
    skills.value = s.items ?? []
    projects.value = p.items ?? []
    interests.value = i.items ?? []
  } catch {
    // 展示内容失败不影响文章区，静默降级到占位数据
  }
}

onMounted(() => {
  loadPosts()
  loadShowcase()
})

const skillGroups = computed(() => {
  const map = new Map<string, SkillItem[]>()
  for (const s of skills.value) {
    const arr = map.get(s.category) ?? []
    arr.push(s)
    map.set(s.category, arr)
  }
  return [...map.entries()]
})

// 占位：库里没数据时用 mock，布局先看得到
const displaySkillGroups = computed<[string, SkillItem[]][]>(() => {
  if (skillGroups.value.length > 0) return skillGroups.value
  return [
    [
      '技术栈待补充',
      mockSkills.map((m) => ({
        id: m.id,
        name: m.name,
        icon: '',
        level: m.level,
        years: 0,
        description: m.note,
        evidenceUrl: '',
        category: m.category,
        sort: 0,
      })),
    ],
  ]
})

const displayProjects = computed<ProjectItem[]>(() => {
  if (projects.value.length > 0) return projects.value
  return mockProjects.map((m, i) => ({
    id: -1 - i,
    slug: '',
    name: m.name,
    summary: m.summary,
    coverUrl: '',
    role: m.role,
    techStack: m.stack.join(','),
    repoUrl: '',
    demoUrl: '',
    isFeatured: true,
    startedAt: null,
    endedAt: null,
  }))
})

const displayInterests = computed<InterestItem[]>(() => {
  if (interests.value.length > 0) return interests.value.filter((i) => i.category === interestTab.value)
  return mockInterests
    .filter((m) => m.category === interestTab.value)
    .map((m) => ({
      id: -1 - m.id,
      category: m.category,
      title: m.title,
      subtitle: m.subtitle,
      coverUrl: '',
      note: m.note,
      linkUrl: '',
    }))
})

const tabItems = [
  { key: 'music', label: '音乐' },
  { key: 'game', label: '游戏' },
  { key: 'reading', label: '阅读' },
  { key: 'life', label: '生活' },
]

const roles = [
  { label: '前端工程师', href: '#skills' },
  { label: 'Go 后端', href: '#skills' },
  { label: 'AI 应用开发', href: '#projects' },
]
</script>

<template>
  <!-- 1. Hero -->
  <section id="home" class="scroll-mt-20 min-h-[70vh] flex items-center pt-10">
    <div class="w-full max-w-[1120px] mx-auto px-6">
      <p class="text-sm text-ink-2 mb-2.5">我是一名</p>
      <h1 class="font-serif text-[clamp(34px,5vw,56px)] leading-[1.1] tracking-tight mb-5">
        写代码，也写生活
      </h1>
      <ul class="flex flex-wrap gap-2.5 mb-5 list-none p-0 m-0">
        <li v-for="r in roles" :key="r.label">
          <a
            :href="r.href"
            class="inline-block px-3.5 py-1.5 rounded-full border border-line text-sm text-ink-2 transition-colors hover:border-primary hover:text-primary"
          >
            {{ r.label }}
          </a>
        </li>
      </ul>
      <p class="text-ink-2 max-w-[46ch] mb-7">
        这里放一句自我介绍：在做什么方向、做过什么、想聊什么。
      </p>
      <div class="flex gap-3">
        <a-button type="primary" size="large" @click="router.push('/posts')">看文章</a-button>
        <a-button size="large" href="#contact">联系我</a-button>
      </div>
    </div>
  </section>

  <!-- 2. 关于 -->
  <section id="about" class="scroll-mt-20 py-16 border-t border-line">
    <div class="max-w-[1120px] mx-auto px-6">
      <div class="flex items-baseline justify-between gap-4 mb-7">
        <h2 class="text-[26px] font-semibold tracking-tight">关于我</h2>
        <span class="text-sm text-ink-2">简介与时间线</span>
      </div>
      <div class="grid gap-5 md:grid-cols-2">
        <div>
          <a-skeleton active :paragraph="{ rows: 5 }" />
          <p class="text-[13px] text-ink-2 mt-4">个人简介待补充</p>
        </div>
        <div>
          <a-skeleton active :paragraph="{ rows: 4 }" />
          <p class="text-[13px] text-ink-2 mt-4">工作/教育时间线待补充</p>
        </div>
      </div>
    </div>
  </section>

  <!-- 3. 技术栈 -->
  <section id="skills" class="scroll-mt-20 py-16 border-t border-line">
    <div class="max-w-[1120px] mx-auto px-6">
      <div class="flex items-baseline justify-between gap-4 mb-7">
        <div>
          <h2 class="text-[26px] font-semibold tracking-tight">技术栈</h2>
          <p class="text-sm text-ink-2 mt-1">每一档都要跟一句「用它做过什么」，否则只是清单</p>
        </div>
      </div>

      <div
        v-for="[category, items] in displaySkillGroups"
        :key="category"
        class="mb-8 last:mb-0"
      >
        <h3 class="text-[15px] text-ink-2 mb-3.5">{{ category }}</h3>
        <div class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          <a-card v-for="s in items" :key="s.id" :body-style="{ padding: '18px 20px' }">
            <div class="flex items-baseline justify-between mb-2.5">
              <span class="font-medium">{{ s.name }}</span>
              <span class="text-[12.5px] text-ink-2">{{ s.level }} · {{ levelText[s.level] }}</span>
            </div>
            <a-progress
              :percent="(s.level / 5) * 100"
              :show-info="false"
              size="small"
              :stroke-color="'var(--c-primary)'"
            />
            <p class="text-[13px] text-ink-2 mt-2.5 line-clamp-2">
              {{ s.description || '「用它做过什么」还没填' }}
            </p>
          </a-card>
        </div>
      </div>
    </div>
  </section>

  <!-- 4. 作品 -->
  <section id="projects" class="scroll-mt-20 py-16 border-t border-line">
    <div class="max-w-[1120px] mx-auto px-6">
      <div class="flex items-baseline justify-between gap-4 mb-7">
        <div>
          <h2 class="text-[26px] font-semibold tracking-tight">开发过什么</h2>
          <p class="text-sm text-ink-2 mt-1">一句话说清「是什么 + 解决了什么」</p>
        </div>
      </div>

      <div class="grid gap-5 md:grid-cols-2">
        <a
          v-for="p in displayProjects"
          :key="p.id"
          class="block cursor-pointer rounded-[10px] border border-line bg-surface p-5 transition-colors hover:border-ink-2"
          @click="goProject(p)"
        >
          <h3 class="text-[17px] font-medium mb-2">{{ p.name }}</h3>
          <p class="text-[13.5px] text-ink-2 line-clamp-2">{{ p.summary }}</p>
          <div class="mt-3.5 text-[12.5px] text-ink-2">{{ p.role || '角色待补充' }}</div>
          <div v-if="p.techStack" class="flex flex-wrap gap-1.5 mt-3">
            <a-tag v-for="t in p.techStack.split(',')" :key="t" class="m-0">{{ t.trim() }}</a-tag>
          </div>
        </a>
      </div>
    </div>
  </section>

  <!-- 5. 爱好 -->
  <section id="interests" class="scroll-mt-20 py-16 border-t border-line">
    <div class="max-w-[1120px] mx-auto px-6">
      <div class="flex items-baseline justify-between gap-4 mb-5">
        <div>
          <h2 class="text-[26px] font-semibold tracking-tight">爱好</h2>
          <p class="text-sm text-ink-2 mt-1">靠「具体」取胜：哪首、为什么喜欢</p>
        </div>
      </div>

      <a-tabs v-model:active-key="interestTab" :items="tabItems" />

      <CardRail>
        <li v-for="i in displayInterests" :key="i.id" class="rail-item">
          <div class="h-full rounded-[10px] border border-line bg-surface p-5">
            <h3 class="text-[16px] font-medium mb-1">{{ i.title }}</h3>
            <p class="text-[13px] text-ink-2">{{ i.subtitle }}</p>
            <p class="text-[13.5px] text-ink-2 mt-2.5 line-clamp-2">
              {{ i.note || '一句为什么喜欢' }}
            </p>
          </div>
        </li>
      </CardRail>
    </div>
  </section>

  <!-- 6. 文章轨道 -->
  <section id="articles" class="scroll-mt-20 py-16 border-t border-line">
    <div class="max-w-[1120px] mx-auto px-6">
      <div class="flex items-baseline justify-between gap-4 mb-7">
        <div>
          <h2 class="text-[26px] font-semibold tracking-tight">文章</h2>
          <p class="text-sm text-ink-2 mt-1">点开是全屏预览，关掉回到原位</p>
        </div>
        <a class="cursor-pointer text-sm text-ink-2 hover:text-ink" @click="router.push('/posts')">查看全部 →</a>
      </div>

      <SkeletonBlock v-if="state === 'loading'" variant="card" :count="3" />

      <a-result
        v-else-if="state === 'error'"
        status="warning"
        title="文章没加载出来"
        :sub-title="problemTitle"
      >
        <template #extra>
          <a-button @click="loadPosts">重试</a-button>
        </template>
      </a-result>

      <a-empty v-else-if="posts.length === 0" description="还没有文章，登录后台写第一篇" />

      <CardRail v-else>
        <li v-for="(p, idx) in posts" :key="p.id" class="rail-item">
          <PostCard :post="p" :priority="idx === 0 ? 'high' : undefined" />
        </li>
      </CardRail>
    </div>
  </section>

  <!-- 7. 足迹 -->
  <section id="map" class="scroll-mt-20 py-16 border-t border-line">
    <div class="max-w-[1120px] mx-auto px-6">
      <div class="flex items-baseline justify-between gap-4 mb-7">
        <div>
          <h2 class="text-[26px] font-semibold tracking-tight">足迹</h2>
          <p class="text-sm text-ink-2 mt-1">点亮去过的城市，标出现在在哪</p>
        </div>
      </div>
      <a-empty description="地图待接入：录了第一个足迹点后再加载高德，空地图比没有更糟" />
    </div>
  </section>

  <!-- 8. 联系 -->
  <section id="contact" class="scroll-mt-20 py-16 border-t border-line">
    <div class="max-w-[1120px] mx-auto px-6">
      <h2 class="text-[26px] font-semibold tracking-tight mb-7">联系</h2>
      <div class="flex flex-wrap gap-2">
        <a-tag class="m-0">邮箱待补充</a-tag>
        <a-tag class="m-0">GitHub 待补充</a-tag>
      </div>
    </div>
  </section>
</template>
