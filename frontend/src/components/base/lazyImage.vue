<script setup lang="ts">
import { ref } from 'vue'

/**
 * 全站唯一图片组件。业务里不许裸写 <img>。
 * width/height 必传：否则图加载完页面会跳动（CLS）。
 */
interface Props {
  src: string
  alt: string
  width: number
  height: number
  /** 首屏第一张传 'high'（LCP 元素） */
  priority?: 'high'
  fit?: 'cover' | 'contain'
}

const props = withDefaults(defineProps<Props>(), { fit: 'cover' })
const loaded = ref(false)
</script>

<template>
  <div
    class="relative w-full overflow-hidden bg-muted"
    :style="{ aspectRatio: `${props.width} / ${props.height}` }"
  >
    <img
      v-if="props.src"
      :src="props.src"
      :alt="props.alt"
      :width="props.width"
      :height="props.height"
      :loading="props.priority === 'high' ? 'eager' : 'lazy'"
      :fetchpriority="props.priority"
      decoding="async"
      class="w-full h-full transition-opacity duration-150"
      :style="{ objectFit: props.fit, opacity: loaded ? 1 : 0 }"
      @load="loaded = true"
    />
  </div>
</template>
