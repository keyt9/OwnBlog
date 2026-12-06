<script setup lang="ts">
import SkeletonBlock from '@/components/base/SkeletonBlock.vue'
</script>

<template>
  <div>
    <div class="mb-6">
      <h1 class="text-[22px] font-semibold tracking-tight">内容看板</h1>
      <p class="text-sm text-ink-2 mt-0.5">PV/UV、文章排行接入后放这里，现在先占位。</p>
    </div>

    <a-alert
      class="mb-6"
      type="info"
      show-icon
      message="监控指标占位"
      description="QPS、P95、错误率、UV、资源水位由 /admin/ops/metrics 提供（ops:read 仅超管可见），接入后这里换成真实统计卡片与趋势图。"
    />

    <SkeletonBlock variant="stat" :count="4" />
    <div class="mt-7">
      <SkeletonBlock variant="card" :count="2" />
    </div>
  </div>
</template>
