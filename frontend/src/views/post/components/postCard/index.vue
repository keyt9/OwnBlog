<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import type { PostListItem } from '@/types/api'
import LazyImage from '@/components/base/lazyImage.vue'

interface Props {
  post: PostListItem
  priority?: 'high'
}

const props = defineProps<Props>()

const router = useRouter()
const goDetail = () => router.push(`/posts/${props.post.slug}`)

const dateText = computed(() => {
  if (!props.post.publishedAt) return '未发布'
  const d = new Date(props.post.publishedAt)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
})
</script>

<template>
  <!-- 整卡可点：<a> 撑满 + 方法内 router.push，模板不出现 RouterLink -->
  <a
    class="block h-full cursor-pointer rounded-[10px] overflow-hidden border border-line bg-surface transition-colors hover:border-ink-2"
    @click="goDetail"
  >
    <LazyImage
      v-if="props.post.coverUrl"
      :src="props.post.coverUrl"
      :alt="props.post.title"
      :width="640"
      :height="360"
      :priority="props.priority"
    />
    <div class="p-5">
      <h3 class="text-[17px] font-medium leading-snug line-clamp-2 mb-2">{{ props.post.title }}</h3>
      <p v-if="props.post.summary" class="text-[13.5px] text-ink-2 line-clamp-2">
        {{ props.post.summary }}
      </p>
      <div class="flex items-center gap-2 mt-3.5 text-[12.5px] text-ink-2">
        <span>{{ dateText }}</span>
        <span aria-hidden="true">·</span>
        <span>{{ props.post.readingTime || 1 }} 分钟</span>
        <template v-if="props.post.likeCount">
          <span aria-hidden="true">·</span>
          <span>{{ props.post.likeCount }} 赞</span>
        </template>
      </div>
      <div v-if="props.post.tags.length" class="flex flex-wrap gap-1.5 mt-3">
        <a-tag v-for="t in props.post.tags.slice(0, 3)" :key="t" class="m-0">{{ t }}</a-tag>
      </div>
    </div>
  </a>
</template>
