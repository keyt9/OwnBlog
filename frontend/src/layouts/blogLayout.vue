<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { RouterView, useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

// 页面跳转统一走方法内的 router.push，模板里不出现 RouterLink
const goSection = (id: string) => router.push({ path: '/', hash: `#${id}` })

const scrolled = ref(false)
const activeAnchor = ref('home')

// 锚点顺序即导航顺序。「联系」不进导航：Hero CTA 与页脚可达。
const navItems = [
  { id: 'about', label: '关于' },
  { id: 'skills', label: '技术栈' },
  { id: 'projects', label: '作品' },
  { id: 'interests', label: '爱好' },
  { id: 'articles', label: '文章' },
  { id: 'map', label: '足迹' },
]

let observer: IntersectionObserver | null = null

function onScroll() {
  scrolled.value = window.scrollY > 20
}

onMounted(async () => {
  window.addEventListener('scroll', onScroll, { passive: true })
  onScroll()
  await userStore.fetchProfile()

  // 用 IntersectionObserver 而不是 scroll 事件算位置——后者是强制同步布局
  const sections = navItems
    .map((i) => document.getElementById(i.id))
    .filter((el): el is HTMLElement => Boolean(el))

  if (sections.length && typeof IntersectionObserver !== 'undefined') {
    observer = new IntersectionObserver(
      (entries) => {
        for (const e of entries) if (e.isIntersecting) activeAnchor.value = e.target.id
      },
      { rootMargin: '-72px 0px -60% 0px', threshold: 0 },
    )
    sections.forEach((s) => observer?.observe(s))
  }
})

onUnmounted(() => {
  window.removeEventListener('scroll', onScroll)
  observer?.disconnect()
})

const isActive = (id: string) => route.name === 'home' && activeAnchor.value === id

const userMenu = [
  { key: 'admin', label: '后台管理' },
  { key: 'logout', label: '退出登录' },
]

function onUserMenu({ key }: { key: string | number }) {
  const k = String(key)
  if (k === 'admin') router.push('/admin')
  if (k === 'logout') {
    userStore.logout()
    router.push('/')
  }
}
</script>

<template>
  <header
    class="sticky top-0 z-40 h-16 flex items-center transition-colors"
    :class="scrolled ? 'border-b border-line bg-bg/90 backdrop-blur' : 'border-b border-transparent'"
  >
    <div class="w-full max-w-[1120px] mx-auto px-6 flex items-center gap-6">
      <a
        class="shrink-0 cursor-pointer whitespace-nowrap font-serif text-[19px] font-bold tracking-tight"
        @click="router.push('/')"
      >
        OwnBlog
      </a>

      <nav class="hidden md:flex items-center gap-5 mr-auto min-w-0" aria-label="主导航">
        <a
          v-for="item in navItems"
          :key="item.id"
          class="shrink-0 cursor-pointer whitespace-nowrap text-sm pb-1 border-b-2 transition-colors"
          :class="
            isActive(item.id)
              ? 'text-ink border-primary'
              : 'text-ink-2 border-transparent hover:text-ink'
          "
          @click="goSection(item.id)"
        >
          {{ item.label }}
        </a>
      </nav>

      <div class="flex items-center gap-2 ml-auto md:ml-0 shrink-0">
        <template v-if="!userStore.loggedIn">
          <a-button type="text" @click="router.push('/login')">登录</a-button>
          <a-button type="primary" @click="router.push('/login?mode=register')">注册</a-button>
        </template>

        <template v-else>
          <a-button
            v-if="userStore.hasPerm('post:publish')"
            type="text"
            @click="router.push('/admin')"
          >
            后台
          </a-button>
          <a-dropdown :trigger="['click']">
            <a-button type="text" class="max-w-[160px]">
              <span class="truncate">
                {{ userStore.user?.nickname || userStore.user?.username || '已登录' }}
              </span>
            </a-button>
            <template #overlay>
              <a-menu :items="userMenu" @click="onUserMenu" />
            </template>
          </a-dropdown>
        </template>
      </div>
    </div>
  </header>

  <main>
    <RouterView />
  </main>

  <footer class="border-t border-line py-8">
    <div class="max-w-[1120px] mx-auto px-6 flex flex-wrap justify-between gap-3 text-[13px] text-ink-2">
      <span>© {{ new Date().getFullYear() }} OwnBlog</span>
      <span>Go + Vue3 · 持续施工中</span>
    </div>
  </footer>
</template>
