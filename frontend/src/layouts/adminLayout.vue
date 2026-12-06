<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterView, useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const collapsed = ref(false)

// 没有顶部导航栏：Sider 是唯一导航
const menu = [
  { key: '/admin', label: '内容看板' },
  { key: '/admin/posts', label: '文章' },
  { key: '/admin/comments', label: '评论' },
  { key: '/admin/taxonomy', label: '分类与标签' },
  { key: '/admin/showcase', label: '展示内容' },
  { key: '/admin/footprints', label: '足迹' },
]

// 用路径前缀匹配，否则停在子路由（如 /admin/posts/2/edit）时菜单不高亮
const selectedKeys = computed(() => {
  const hit = menu
    .filter((m) => route.path === m.key || route.path.startsWith(m.key + '/'))
    .sort((a, b) => b.key.length - a.key.length)[0]
  return hit ? [hit.key] : ['/admin']
})

// a-menu 的 click 事件参数是 MenuInfo，显式标注避免模板解构退化成 any
function onMenuClick({ key }: { key: string | number }) {
  router.push(String(key))
}

onMounted(() => {
  if (!userStore.user) userStore.fetchProfile()
})
</script>

<template>
  <a-layout class="min-h-screen">
    <a-layout-sider v-model:collapsed="collapsed" collapsible :width="220" theme="light">
      <div class="h-14 flex items-center px-4 font-serif text-[17px] font-bold">
        <a class="cursor-pointer text-ink" @click="router.push('/')">OwnBlog</a>
      </div>

      <a-menu
        mode="inline"
        :selected-keys="selectedKeys"
        :items="menu"
        @click="onMenuClick"
      />

      <div class="px-4 py-4 text-[13px] text-ink-2 border-t border-line mt-2">
        <a class="block mb-1 cursor-pointer" @click="router.push('/')">← 回前台</a>
        <span class="truncate block">
          {{ userStore.user?.nickname || userStore.user?.username || '未登录' }}
        </span>
      </div>
    </a-layout-sider>

    <a-layout>
      <a-layout-content class="p-6 min-w-0">
        <RouterView />
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>
