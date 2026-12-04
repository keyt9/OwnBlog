<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { PostListItem } from '@/types/api'
import LazyImage from '@/components/base/LazyImage.vue'

interface Props {
  post: PostListItem
  priority?: 'high'
}

const props = defineProps<Props>()

const dateText = computed(() => {
  if (!props.post.publishedAt) return '未发布'
  const d = new Date(props.post.publishedAt)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
})
</script>

<template>
  <!-- 整卡可点：用 <a> 撑满，而不是给 div 绑 click（键盘和右键都不好用） -->
  <RouterLink
    :to="`/posts/${props.post.slug}`"
    class="block h-full rounded-[10px] overflow-hidden border border-line bg-surface transition-colors hover:border-ink-2"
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
  </RouterLink>
</template>
