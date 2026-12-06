<script setup lang="ts">
/**
 * 骨架屏统一走 AntD 的 Skeleton，形状必须和真实内容一致：
 * 形状不一致，数据到位时整页跳动，比白屏更难受。
 */
interface Props {
  variant?: 'card' | 'text' | 'stat'
  count?: number
}

const props = withDefaults(defineProps<Props>(), { variant: 'card', count: 3 })
</script>

<template>
  <a-skeleton v-if="props.variant === 'text'" active :paragraph="{ rows: props.count }" />

  <div v-else-if="props.variant === 'stat'" class="flex flex-wrap gap-4">
    <a-card v-for="i in props.count" :key="i" class="flex-1 min-w-[160px]">
      <a-skeleton active :title="{ width: 60 }" :paragraph="{ rows: 1, width: 80 }" />
    </a-card>
  </div>

  <div v-else class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
    <a-card v-for="i in props.count" :key="i" :body-style="{ padding: 0 }">
      <a-skeleton active avatar :paragraph="{ rows: 3 }" />
    </a-card>
  </div>
</template>
