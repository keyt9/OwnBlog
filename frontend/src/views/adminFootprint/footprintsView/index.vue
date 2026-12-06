<script setup lang="ts">
import SkeletonBlock from '@/components/base/skeletonBlock.vue'
</script>

<template>
  <div>
    <div class="mb-6">
      <h1 class="text-[22px] font-semibold tracking-tight">足迹</h1>
      <p class="text-sm text-ink-2 mt-0.5">点亮去过的城市 + 标出「现在在哪」（全局只能一个）</p>
    </div>

    <a-alert
      class="mb-6"
      type="info"
      show-icon
      message="足迹录入与地图还没接"
      description="表（footprints）已建好，含「当前唯一」的部分唯一索引。下一步：录点表单（按城市中心点选点，不自动定位）+ 首页地图打 icon。"
    />

    <a-card>
      <a-empty description="暂无足迹数据，接入后在这里维护点亮城市与当前所在" />
    </a-card>

    <div class="mt-6">
      <SkeletonBlock variant="text" :count="4" />
    </div>
  </div>
</template>
